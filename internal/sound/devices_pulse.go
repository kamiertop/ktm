package sound

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jfreymuth/pulse"
	"github.com/jfreymuth/pulse/proto"
)

// PulseAudio port availability and direction values. A port is only
// unavailable when the server says so explicitly; unknown stays selectable.
const (
	pulsePortUnavailable = 1 // PA_PORT_AVAILABLE_NO
	pulsePortOutput      = 1 // PA_DIRECTION_OUTPUT
)

// usePulseSink opens an output on the selected sink. When opening fails
// after a port or profile change, restore the previous route.
func usePulseSink(device string, open func(string) error) (err error) {
	if device == "auto" || device == "" {
		return open("")
	}
	client, err := pulseClient()
	if err != nil {
		return err
	}
	defer client.Close()
	target, isPort := strings.CutPrefix(device, portPrefix)
	if !isPort {
		if err := client.RawRequest(&proto.LookupSink{SinkName: device}, nil); err != nil {
			return errors.New("所选输出设备不可用")
		}
		return open(device)
	}
	cardName, portName, _ := strings.Cut(target, "/")
	cards, err := pulseCards(client)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(cards, func(c *proto.GetCardInfoReply) bool { return c.CardName == cardName })
	if index < 0 {
		return errors.New("所选输出设备不可用")
	}
	card := cards[index]
	profile := outputProfile(card, portName)
	if profile == "" {
		return errors.New("所选输出设备不可用")
	}
	sinks, err := pulseSinks(client)
	if err != nil {
		return err
	}
	if sink := sinkWithPort(sinks, card.CardIndex, portName); sink != nil {
		if err := activatePort(client, sink, portName); err != nil {
			return err
		}
		if err := open(sink.SinkName); err != nil {
			if sink.ActivePortName != "" && sink.ActivePortName != portName {
				err = errors.Join(err, setSinkPort(client, sink.SinkName, sink.ActivePortName))
			}
			return err
		}
		return nil
	}
	if err := setCardProfile(client, cardName, profile); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, setCardProfile(client, cardName, card.ActiveProfileName))
			for _, sink := range sinks {
				if sink.CardIndex == card.CardIndex && sink.ActivePortName != "" {
					err = errors.Join(err, setSinkPort(client, sink.SinkName, sink.ActivePortName))
				}
			}
		}
	}()
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		current, err := pulseSinks(client)
		if err != nil {
			return err
		}
		if sink := sinkWithPort(current, card.CardIndex, portName); sink != nil {
			if err := activatePort(client, sink, portName); err != nil {
				return err
			}
			return open(sink.SinkName)
		}
		if time.Now().After(deadline) {
			return errors.New("所选输出设备不可用")
		}
	}
}

func setCardProfile(client *pulse.Client, card, profile string) error {
	if err := client.RawRequest(&proto.SetCardProfile{CardIndex: proto.Undefined, CardName: card, ProfileName: profile}, nil); err != nil {
		return fmt.Errorf("switch %s to %s: %w", card, profile, err)
	}
	return nil
}

func pulseDevices() ([]Device, error) {
	client, err := pulseClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	cards, err := pulseCards(client)
	if err != nil {
		return nil, err
	}
	sinks, err := pulseSinks(client)
	if err != nil {
		return nil, err
	}
	return sortedDevices(listPulseOutputs(cards, sinks)), nil
}

func pulseClient() (*pulse.Client, error) {
	client, err := pulse.NewClient(pulse.ClientApplicationName("KTM"), pulse.ClientTimeout(time.Second))
	if err != nil {
		return nil, fmt.Errorf("connect to PulseAudio: %w", err)
	}
	return client, nil
}

// ListSinks exposes names and IDs, but the raw reply also carries the card
// and active port used to tell card ports from standalone sinks.
func pulseSinks(client *pulse.Client) (proto.GetSinkInfoListReply, error) {
	var sinks proto.GetSinkInfoListReply
	if err := client.RawRequest(&proto.GetSinkInfoList{}, &sinks); err != nil {
		return nil, fmt.Errorf("list PulseAudio outputs: %w", err)
	}
	return sinks, nil
}

func pulseCards(client *pulse.Client) (proto.GetCardInfoListReply, error) {
	var cards proto.GetCardInfoListReply
	if err := client.RawRequest(&proto.GetCardInfoList{}, &cards); err != nil {
		return nil, fmt.Errorf("list PulseAudio cards: %w", err)
	}
	return cards, nil
}

// listPulseOutputs offers every selectable card port, whether or not a sink
// for it exists yet, plus the sinks no card port describes. Entries are
// stable across profile changes: a port keeps its ID when its profile is
// activated or dropped.
func listPulseOutputs(cards proto.GetCardInfoListReply, sinks proto.GetSinkInfoListReply) []Device {
	devices := make([]Device, 0, len(sinks)+len(cards))
	ported := make(map[uint32]bool, len(cards))
	for _, card := range cards {
		description := card.CardName
		if v, ok := card.Properties["device.description"]; ok {
			description = v.String()
		}
		for _, port := range card.Ports {
			if port.Direction&pulsePortOutput == 0 {
				continue
			}
			ported[card.CardIndex] = true
			if port.Available == pulsePortUnavailable {
				continue
			}
			var product string
			if v, ok := port.Properties["device.product.name"]; ok {
				product = v.String()
			}
			devices = append(devices, Device{
				ID:   portPrefix + card.CardName + "/" + port.Name,
				Name: outputName(description, port.Description, product, sinkWithPort(sinks, card.CardIndex, port.Name)),
			})
		}
	}
	// Software sinks, or hardware the server describes without port details.
	for _, sink := range sinks {
		if !ported[sink.CardIndex] && sinkSelectable(sink) {
			devices = append(devices, Device{ID: sink.SinkName, Name: sink.Device})
		}
	}
	return devices
}

// outputProfile returns the highest-priority profile with a sink that drives
// port, or "" when the card has no such profile or the port is unavailable.
func outputProfile(card *proto.GetCardInfoReply, portName string) string {
	drives := make(map[string]bool)
	for _, port := range card.Ports {
		if port.Name == portName && port.Direction&pulsePortOutput != 0 && port.Available != pulsePortUnavailable {
			for _, profile := range port.Profiles {
				drives[profile.Name] = true
			}
		}
	}
	best, priority := "", uint32(0)
	for _, profile := range card.Profiles {
		if drives[profile.Name] && profile.NumSinks > 0 && (best == "" || profile.Priority > priority) {
			best, priority = profile.Name, profile.Priority
		}
	}
	return best
}

// sinkWithPort finds the sink that can drive a card port, whichever of its
// ports is active.
func sinkWithPort(sinks proto.GetSinkInfoListReply, card uint32, port string) *proto.GetSinkInfoReply {
	for _, sink := range sinks {
		if sink.CardIndex != card {
			continue
		}
		for _, p := range sink.Ports {
			if p.Name == port {
				return sink
			}
		}
	}
	return nil
}

// activatePort makes port the sink's active port. The sink keeps its name,
// so streams already on it follow along.
func activatePort(client *pulse.Client, sink *proto.GetSinkInfoReply, port string) error {
	if sink.ActivePortName == port {
		return nil
	}
	return setSinkPort(client, sink.SinkName, port)
}

func setSinkPort(client *pulse.Client, sink, port string) error {
	if err := client.RawRequest(&proto.SetSinkPort{SinkIndex: proto.Undefined, SinkName: sink, Port: port}, nil); err != nil {
		return fmt.Errorf("activate %s on %s: %w", port, sink, err)
	}
	return nil
}

// sinkSelectable keeps sinks whose ports are not all explicitly unavailable;
// sinks without port information stay selectable.
func sinkSelectable(sink *proto.GetSinkInfoReply) bool {
	if len(sink.Ports) == 0 {
		return true
	}
	for _, port := range sink.Ports {
		if port.Available != pulsePortUnavailable {
			return true
		}
	}
	return false
}

// outputName prefers the product attached to the port, such as the monitor
// on an HDMI output. A sink that drives exactly this port and is described
// more specifically than its card, as on UCM interfaces, lends its
// description; otherwise the card and port descriptions tell the outputs
// apart, and keep doing so whichever one the active profile currently drives.
func outputName(card, port, product string, sink *proto.GetSinkInfoReply) string {
	switch {
	case product != "":
		return card + " [" + product + "]"
	case sink != nil && len(sink.Ports) == 1 && sink.Device != card:
		return sink.Device
	default:
		return card + " " + port
	}
}
