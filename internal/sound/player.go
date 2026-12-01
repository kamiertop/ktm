// Package sound decodes local audio and routes it through GStreamer.
package sound

import (
	"errors"
	"log/slog"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"
)

func gstreamerDevices() ([]Device, error) {
	api, err := loadGST()
	if err != nil {
		return nil, err
	}
	var devices []Device
	api.outputDevices(func(device uintptr) bool {
		sink := api.createElement(device, 0)
		if sink == nil {
			return false
		}
		defer api.objectUnref(uintptr(unsafe.Pointer(sink)))
		id := api.outputID(sink)
		if id != "" {
			devices = append(devices, Device{id, api.ownedString(api.displayName(device))})
		}
		return false
	})
	return sortedDevices(devices), nil
}

type Event int

const (
	Failed  Event = -1
	Started Event = 1
	Ended   Event = 2
)

type Player struct {
	api  *gstAPI
	p    uintptr
	done chan struct{}
	// device is the output this stream was opened on. It is empty when the
	// stream follows the system default, either because "auto" was requested
	// or because the requested output was not present.
	device string
}

// Open prepares the stream paused, so a replacement output can be checked
// before the old stream is released. A missing output is not an error: the
// stream then follows the system default and Device reports the fallback.
func Open(path, device string, volume float32) (*Player, error) {
	return open(path, device, volume, false)
}

// Device returns the ID of the output playing this stream, or an empty
// string while the system default is used.
func (p *Player) Device() string { return p.device }

func open(path, device string, gain float32, silent bool) (*Player, error) {
	api, err := loadGST()
	if err != nil {
		return nil, err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := api.ownedString(api.filenameToURI(path, 0))
	if uri == "" {
		return nil, errors.New("无效文件路径")
	}
	pipeline := api.factoryMake("playbin", 0)
	if pipeline == 0 {
		return nil, errors.New("GStreamer 播放组件不可用")
	}
	p := &Player{api: api, p: pipeline, done: make(chan struct{})}
	switch {
	case silent:
		// Tests drive the clock through a fake sink that makes no sound.
		if !api.useSink(pipeline, api.audioSink(device, true)) {
			p.Close()
			return nil, errors.New("GStreamer 播放组件不可用")
		}
	case device != "auto":
		// A port ID may need its card switched before the sink exists. An
		// offline or failing output keeps the preference: playbin selects
		// the system default for this stream and Device reports the fallback.
		if sink, err := sinkFor(device); err != nil {
			slog.Debug("audio output unavailable, using the system default", "device", device, "error", err)
		} else if api.useSink(pipeline, api.audioSink(sink, false)) {
			p.device = device
		}
	}
	api.utilSetObjectArg(pipeline, "flags", gstPlayFlagAudio)
	var location gValue
	api.valueInit(&location, gTypeString)
	api.valueSetString(&location, uri)
	api.setProperty(pipeline, "uri", &location)
	api.valueUnset(&location)
	p.Volume(gain)
	if api.setState(pipeline, gstStatePaused) == gstStateFailure ||
		api.getState(pipeline, nil, nil, uint64(4*time.Second)) != gstStateSuccess {
		p.Close()
		return nil, errors.New("无法打开文件或音频输出设备")
	}
	return p, nil
}

// useSink routes the pipeline through sink. A zero sink reports false and
// leaves the pipeline on GStreamer's automatic sink selection.
func (api *gstAPI) useSink(pipeline, sink uintptr) bool {
	if sink == 0 {
		return false
	}
	api.objectRefSink(sink)
	var value gValue
	api.valueInit(&value, api.elementType())
	api.valueSetObject(&value, sink)
	api.setProperty(pipeline, "audio-sink", &value)
	api.valueUnset(&value)
	api.objectUnref(sink)
	return true
}

func (api *gstAPI) audioSink(id string, silent bool) uintptr {
	if silent {
		sink := api.factoryMake("fakesink", 0)
		if sink != 0 {
			api.utilSetObjectArg(sink, "sync", "true")
		}
		return sink
	}
	if runtime.GOOS == "linux" {
		// Linux IDs are PulseAudio sink names, which pulsesink takes directly.
		// Going through the device provider would only add a second, possibly
		// stale, view of the same server.
		sink := api.factoryMake("pulsesink", 0)
		if sink != 0 {
			api.utilSetObjectArg(sink, "device", id)
		}
		return sink
	}
	// Windows and macOS take the device from the provider that enumerated it.
	var selected uintptr
	api.outputDevices(func(device uintptr) bool {
		sink := api.createElement(device, 0)
		if sink == nil {
			return false
		}
		if api.outputID(sink) == id {
			selected = uintptr(unsafe.Pointer(sink))
			return true
		}
		api.objectUnref(uintptr(unsafe.Pointer(sink)))
		return false
	})
	return selected
}

// Watch holds its own reference until all pending event delivery ends.
func (p *Player) Watch(fn func(Event)) {
	api := p.api
	api.objectRef(p.p)
	bus := api.getBus(p.p)
	go func() {
		defer api.objectUnref(p.p)
		defer api.objectUnref(bus)
		for {
			select {
			case <-p.done:
				return
			default:
			}
			if event := p.nextEvent(bus); event != 0 {
				fn(event)
				if event == Failed || event == Ended {
					return
				}
			}
		}
	}()
}

func (p *Player) nextEvent(bus uintptr) Event {
	msg := p.api.busPopFiltered(bus, uint64(100*time.Millisecond), gstMessageError|gstMessageEOS|gstMessageStateChanged)
	if msg == nil {
		return 0
	}
	defer p.api.messageUnref(msg)
	switch msg.kind {
	case gstMessageError:
		return Failed
	case gstMessageEOS:
		return Ended
	case gstMessageStateChanged:
		if msg.source == p.p {
			var state int32
			p.api.parseStateChanged(msg, nil, &state, nil)
			if state == gstStatePlaying {
				return Started
			}
		}
	}
	return 0
}

func (p *Player) Close() {
	close(p.done)
	p.api.setState(p.p, gstStateNull)
	p.api.objectUnref(p.p)
}

func (p *Player) Pause(paused bool) bool {
	state := int32(gstStatePlaying)
	if paused {
		state = gstStatePaused
	}
	return p.api.setState(p.p, state) != gstStateFailure
}

func (p *Player) Volume(v float32) {
	var value gValue
	p.api.valueInit(&value, gTypeDouble)
	p.api.valueSetDouble(&value, float64(v))
	p.api.setProperty(p.p, "volume", &value)
	p.api.valueUnset(&value)
}

func (p *Player) Position() time.Duration {
	var pos int64
	p.api.queryPosition(p.p, gstFormatTime, &pos)
	return time.Duration(max(0, pos))
}

func (p *Player) Seek(pos time.Duration) bool {
	return p.api.seekSimple(p.p, gstFormatTime, gstSeekFlush, int64(pos)) != 0
}
