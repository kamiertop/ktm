package sound

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jfreymuth/pulse/proto"
)

// PulseAudio port availability values.
const (
	availableUnknown uint32 = 0
	availableNo      uint32 = 1
	availableYes     uint32 = 2
)

type profileSpec struct {
	name     string
	priority uint32
	sinks    uint32
}

type portSpec struct {
	name        string
	description string
	product     string // device.product.name, when the port reports one
	available   uint32
	direction   byte
	profiles    []string
}

// fill sets named fields on an anonymous struct value. The profile, port and
// sink-port structs in the proto package cannot be spelled out without copying
// upstream version tags that go vet rejects, so they are built by reflection.
func fill(v reflect.Value, fields map[string]any) reflect.Value {
	for name, value := range fields {
		switch x := value.(type) {
		case string:
			v.FieldByName(name).SetString(x)
		case uint32:
			v.FieldByName(name).SetUint(uint64(x))
		case byte:
			v.FieldByName(name).SetUint(uint64(x))
		default:
			v.FieldByName(name).Set(reflect.ValueOf(value))
		}
	}
	return v
}

func card(index uint32, name, description, active string, profiles []profileSpec, ports []portSpec) *proto.GetCardInfoReply {
	c := &proto.GetCardInfoReply{CardIndex: index, CardName: name, ActiveProfileName: active,
		Properties: proto.PropList{"device.description": proto.PropListString(description)}}
	ps := reflect.ValueOf(&c.Profiles).Elem()
	for _, p := range profiles {
		ps = reflect.Append(ps, fill(reflect.New(ps.Type().Elem()).Elem(), map[string]any{
			"Name": p.name, "Priority": p.priority, "NumSinks": p.sinks,
		}))
	}
	reflect.ValueOf(&c.Profiles).Elem().Set(ps)

	ts := reflect.ValueOf(&c.Ports).Elem()
	for _, p := range ports {
		port := fill(reflect.New(ts.Type().Elem()).Elem(), map[string]any{
			"Name": p.name, "Description": p.description, "Available": p.available, "Direction": p.direction,
		})
		if p.product != "" {
			fill(port, map[string]any{"Properties": proto.PropList{"device.product.name": proto.PropListString(p.product)}})
		}
		supported := port.FieldByName("Profiles")
		for _, name := range p.profiles {
			supported = reflect.Append(supported, fill(reflect.New(supported.Type().Elem()).Elem(), map[string]any{"Name": name}))
		}
		port.FieldByName("Profiles").Set(supported)
		ts = reflect.Append(ts, port)
	}
	reflect.ValueOf(&c.Ports).Elem().Set(ts)
	return c
}

// sink builds a sink with the given ports; availability is per port.
type portRef struct {
	name      string
	available uint32
}

func sink(name, device string, cardIndex uint32, activePort string, ports ...portRef) *proto.GetSinkInfoReply {
	s := &proto.GetSinkInfoReply{SinkName: name, Device: device, CardIndex: cardIndex, ActivePortName: activePort}
	ps := reflect.ValueOf(&s.Ports).Elem()
	for _, p := range ports {
		ps = reflect.Append(ps, fill(reflect.New(ps.Type().Elem()).Elem(), map[string]any{"Name": p.name, "Available": p.available}))
	}
	reflect.ValueOf(&s.Ports).Elem().Set(ps)
	return s
}

// The desktop this was written against: an HDMI card with three monitors of
// which one is active, a USB interface whose jacks each have a sink, a
// classic analog card whose jacks share one sink, and a software sink.
// HDMI cards drive one output at a time.
func desktop() (proto.GetCardInfoListReply, proto.GetSinkInfoListReply) {
	hdmiProfiles := []profileSpec{
		{"off", 0, 0},
		{"output:hdmi-stereo", 5900, 1},
		{"output:hdmi-stereo-extra1", 5700, 1},
		{"output:hdmi-stereo-extra2", 5700, 1},
		{"output:hdmi-stereo-extra3", 5700, 1},
		{"output:hdmi-surround-extra3", 600, 1},
		{"pro-audio", 1, 4},
	}
	hdmi := card(47, "alsa_card.pci-0000_01_00.1", "AD104 High Definition Audio Controller", "output:hdmi-stereo", hdmiProfiles,
		[]portSpec{
			{"hdmi-output-0", "", "MG24Q", availableYes, pulsePortOutput, []string{"output:hdmi-stereo"}},
			{"hdmi-output-1", "", "H27T22", availableYes, pulsePortOutput, []string{"output:hdmi-stereo-extra1"}},
			{"hdmi-output-2", "", "VG245", availableYes, pulsePortOutput, []string{"output:hdmi-stereo-extra2"}},
			{"hdmi-output-3", "", "", availableNo, pulsePortOutput, []string{"output:hdmi-stereo-extra3", "output:hdmi-surround-extra3"}},
		})
	usb := card(48, "alsa_card.usb-Generic_USB_Audio-00", "USB Audio", "HiFi",
		[]profileSpec{{"HiFi", 9000, 3}, {"pro-audio", 1, 4}},
		[]portSpec{
			{"[Out] Headphones", "Headphones", "", availableYes, pulsePortOutput, []string{"HiFi"}},
			{"[Out] Speaker", "Speaker", "", availableNo, pulsePortOutput, []string{"HiFi"}},
			{"[Out] SPDIF", "S/PDIF Output", "", availableUnknown, pulsePortOutput, []string{"HiFi"}},
			{"[In] Mic", "Microphone", "", availableYes, 2, []string{"HiFi"}},
		})
	analog := card(50, "alsa_card.pci-0000_00_1f.3", "Built-in Audio", "output:analog-stereo+input:analog-stereo",
		[]profileSpec{{"output:analog-stereo+input:analog-stereo", 5600, 1}},
		[]portSpec{
			{"analog-output-lineout", "Line Out", "", availableYes, pulsePortOutput, []string{"output:analog-stereo+input:analog-stereo"}},
			{"analog-output-headphones", "Headphones", "", availableYes, pulsePortOutput, []string{"output:analog-stereo+input:analog-stereo"}},
		})
	// A Bluetooth headset negotiated SBC-XQ although AAC ranks higher; the
	// hands-free port only gets a sink by leaving the high-fidelity profile.
	bluez := card(90, "bluez_card.00_AD_D5_B4_3F_03", "HUAWEI FreeBuds Studio", "a2dp-sink-sbc_xq",
		[]profileSpec{
			{"off", 0, 0},
			{"a2dp-sink-sbc", 132, 1},
			{"a2dp-sink-sbc_xq", 131, 1},
			{"a2dp-sink", 133, 1},
			{"headset-head-unit-cvsd", 5, 1},
			{"headset-head-unit", 6, 1},
		},
		[]portSpec{
			{"headphone-output", "模拟耳机", "", availableYes, pulsePortOutput, []string{"a2dp-sink-sbc", "a2dp-sink-sbc_xq", "a2dp-sink"}},
			{"headphone-hf-output", "免提", "", availableYes, pulsePortOutput, []string{"headset-head-unit-cvsd", "headset-head-unit"}},
			{"headphone-input", "免提", "", availableYes, 2, []string{"headset-head-unit-cvsd", "headset-head-unit"}},
		})
	sinks := proto.GetSinkInfoListReply{
		sink("alsa_output.pci-0000_01_00.1.hdmi-stereo", "AD104 数字立体声 (HDMI) [MG24Q]", 47, "hdmi-output-0", portRef{"hdmi-output-0", availableYes}),
		sink("alsa_output.usb-Generic_USB_Audio-00.HiFi__Headphones__sink", "USB Audio Front Headphones", 48, "[Out] Headphones", portRef{"[Out] Headphones", availableYes}),
		sink("alsa_output.usb-Generic_USB_Audio-00.HiFi__Speaker__sink", "USB Audio Speakers", 48, "[Out] Speaker", portRef{"[Out] Speaker", availableNo}),
		sink("alsa_output.usb-Generic_USB_Audio-00.HiFi__SPDIF__sink", "USB Audio S/PDIF Output", 48, "[Out] SPDIF", portRef{"[Out] SPDIF", availableUnknown}),
		// One sink drives both analog jacks; the server picked headphones.
		sink("alsa_output.pci-0000_00_1f.3.analog-stereo", "Built-in Audio Analog Stereo", 50, "analog-output-headphones", portRef{"analog-output-lineout", availableYes}, portRef{"analog-output-headphones", availableYes}),
		sink("bluez_output.00_AD_D5_B4_3F_03.1", "HUAWEI FreeBuds Studio", 90, "headphone-output", portRef{"headphone-output", availableYes}),
		sink("alsa_output.virtual-sink", "Virtual Sink", proto.Undefined, ""),
		sink("alsa_output.muted", "Muted Sink", proto.Undefined, "analog-output", portRef{"analog-output", availableNo}),
		sink("alsa_output.no-port-info", "No Port Info", 49, ""),
	}
	return proto.GetCardInfoListReply{hdmi, usb, analog, bluez}, sinks
}

func TestListPulseOutputs(t *testing.T) {
	cards, sinks := desktop()
	got := sortedDevices(listPulseOutputs(cards, sinks))
	want := []Device{
		// Every monitor is offered, including the two whose profile is not active.
		{ID: "port/alsa_card.pci-0000_01_00.1/hdmi-output-1", Name: "AD104 High Definition Audio Controller [H27T22]"},
		{ID: "port/alsa_card.pci-0000_01_00.1/hdmi-output-0", Name: "AD104 High Definition Audio Controller [MG24Q]"},
		{ID: "port/alsa_card.pci-0000_01_00.1/hdmi-output-2", Name: "AD104 High Definition Audio Controller [VG245]"},
		// Jacks sharing one sink are told apart by port; the shared sink is
		// not listed again.
		{ID: "port/alsa_card.pci-0000_00_1f.3/analog-output-headphones", Name: "Built-in Audio Headphones"},
		{ID: "port/alsa_card.pci-0000_00_1f.3/analog-output-lineout", Name: "Built-in Audio Line Out"},
		// Both Bluetooth outputs are told apart by port, whichever one the
		// active profile currently drives.
		{ID: "port/bluez_card.00_AD_D5_B4_3F_03/headphone-hf-output", Name: "HUAWEI FreeBuds Studio 免提"},
		{ID: "port/bluez_card.00_AD_D5_B4_3F_03/headphone-output", Name: "HUAWEI FreeBuds Studio 模拟耳机"},
		// Sinks no card port describes are listed by name.
		{ID: "alsa_output.no-port-info", Name: "No Port Info"},
		// Ports whose sink is theirs alone keep the description the server gives it.
		{ID: "port/alsa_card.usb-Generic_USB_Audio-00/[Out] Headphones", Name: "USB Audio Front Headphones"},
		{ID: "port/alsa_card.usb-Generic_USB_Audio-00/[Out] SPDIF", Name: "USB Audio S/PDIF Output"},
		// Software sinks; a sink whose only port is explicitly unavailable is hidden.
		{ID: "alsa_output.virtual-sink", Name: "Virtual Sink"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("outputs = %+v\nwant %+v", got, want)
	}

	// Labels must not change meaning with the active profile: a headset in
	// hands-free mode has its sink on the other port, under the same name.
	hfCards, hfSinks := desktop()
	hfCards[3].ActiveProfileName = "headset-head-unit"
	for i, s := range hfSinks {
		if s.CardIndex == 90 {
			hfSinks[i] = sink("bluez_output.00_AD_D5_B4_3F_03.1", "HUAWEI FreeBuds Studio", 90, "headphone-hf-output", portRef{"headphone-hf-output", availableYes})
		}
	}
	bluetooth := func(devices []Device) []Device {
		return slices.DeleteFunc(devices, func(d Device) bool { return !strings.Contains(d.ID, "bluez_card") })
	}
	if a, b := bluetooth(got), bluetooth(sortedDevices(listPulseOutputs(hfCards, hfSinks))); !slices.Equal(a, b) {
		t.Errorf("Bluetooth labels changed with the active profile:\n a2dp: %+v\n hfp:  %+v", a, b)
	}
}

func TestSinkWithPort(t *testing.T) {
	_, sinks := desktop()
	analog := "alsa_output.pci-0000_00_1f.3.analog-stereo"
	// Both jacks resolve to the one sink driving them, whichever is active.
	for _, port := range []string{"analog-output-lineout", "analog-output-headphones"} {
		if got := sinkWithPort(sinks, 50, port); got == nil || got.SinkName != analog {
			t.Errorf("port %s: sink = %+v, want %s", port, got, analog)
		}
	}
	// Ports belong to their card: the analog line out is not on the HDMI card.
	if got := sinkWithPort(sinks, 47, "analog-output-lineout"); got != nil {
		t.Errorf("line out unexpectedly found on the HDMI card: %+v", got)
	}
	// A port whose profile is not active has no sink yet.
	if got := sinkWithPort(sinks, 47, "hdmi-output-1"); got != nil {
		t.Errorf("inactive profile unexpectedly has a sink: %+v", got)
	}
	// The headset negotiated SBC-XQ rather than the top-ranked AAC: the sink
	// on the port is reused, so the codec is left alone.
	if got := sinkWithPort(sinks, 90, "headphone-output"); got == nil || got.SinkName != "bluez_output.00_AD_D5_B4_3F_03.1" {
		t.Errorf("Bluetooth high-fidelity port: sink = %+v", got)
	}
	// The hands-free and microphone ports have no sink in this mode.
	for _, port := range []string{"headphone-hf-output", "headphone-input"} {
		if got := sinkWithPort(sinks, 90, port); got != nil {
			t.Errorf("port %s unexpectedly has a sink: %+v", port, got)
		}
	}
}

func TestOutputProfile(t *testing.T) {
	cards, _ := desktop()
	hdmi := cards[0]
	for port, want := range map[string]string{
		"hdmi-output-0": "output:hdmi-stereo",
		"hdmi-output-1": "output:hdmi-stereo-extra1",
		// Unavailable ports and ports the card does not have cannot be opened.
		"hdmi-output-3": "",
		"hdmi-output-9": "",
	} {
		if got := outputProfile(hdmi, port); got != want {
			t.Errorf("profile for %s = %q, want %q", port, got, want)
		}
	}
	// Stereo beats the surround variants once the monitor is plugged in.
	plugged, _ := desktop()
	plugged[0].Ports[3].Available = availableYes
	if got := outputProfile(plugged[0], "hdmi-output-3"); got != "output:hdmi-stereo-extra3" {
		t.Errorf("profile for hdmi-output-3 = %q, want the stereo profile", got)
	}
	// A fresh switch to a Bluetooth port picks the best codec and the
	// wideband hands-free unit; input ports have no output profile.
	for port, want := range map[string]string{
		"headphone-output":    "a2dp-sink",
		"headphone-hf-output": "headset-head-unit",
		"headphone-input":     "",
	} {
		if got := outputProfile(cards[3], port); got != want {
			t.Errorf("profile for %s = %q, want %q", port, got, want)
		}
	}
}

func TestSystemOutputUsesDefaultSink(t *testing.T) {
	called := false
	err := usePulseSink("auto", func(sink string) error {
		called = true
		if sink != "" {
			t.Errorf("unexpected explicit sink %q", sink)
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("default sink callback called=%t, error=%v", called, err)
	}
}

// restorePulseProfiles puts every card back on the profile it had when the
// test started. Exercising HDMI outputs switches profiles system-wide, and
// the default monitor should not change because a test ran.
func restorePulseProfiles(t *testing.T) {
	t.Helper()
	client, err := pulseClient()
	if err != nil {
		t.Fatal(err)
	}
	cards, err := pulseCards(client)
	client.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		client, err := pulseClient()
		if err != nil {
			t.Error(err)
			return
		}
		defer client.Close()
		for _, c := range cards {
			if err := client.RawRequest(&proto.SetCardProfile{CardIndex: c.CardIndex, ProfileName: c.ActiveProfileName}, nil); err != nil {
				t.Errorf("restore %s to %s: %v", c.CardName, c.ActiveProfileName, err)
			}
		}
	})
}
