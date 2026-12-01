// Package sound decodes and plays local audio.
package sound

import (
	"fmt"
	"sync"
	"time"
)

type Event int

const (
	Failed Event = iota + 1
	Started
	Ended
)

type playback interface {
	Pause(bool) bool
	Seek(time.Duration) bool
	Position() (time.Duration, bool)
	Volume(float32)
	Close()
}

type Player struct {
	playback
	done     chan struct{}
	events   chan Event
	closing  sync.Once
	device   string
	duration time.Duration
	tags     TrackTags
}

// Open prepares a paused local stream. An unavailable preferred device
// falls back to the system output, which Device reports as an empty ID.
func Open(path, device string, volume float32) (*Player, error) {
	return open(path, device, volume, false)
}

// OpenAt validates and prepares a position before changing the output route.
func OpenAt(path, device string, volume float32, position time.Duration) (*Player, error) {
	return openAt(path, device, volume, position, false)
}

func open(path, device string, volume float32, silent bool) (*Player, error) {
	return openAt(path, device, volume, 0, silent)
}

func openAt(path, device string, volume float32, position time.Duration, silent bool) (*Player, error) {
	d, err := openDecoder(path)
	if err != nil {
		return nil, err
	}
	frame := seekFrame(position, d.SampleRate(), d.Len())
	if frame > 0 {
		if err := d.SetPosition(frame); err != nil {
			d.Close()
			return nil, fmt.Errorf("无法恢复播放进度: %w", err)
		}
	}
	p := &Player{
		done: make(chan struct{}), events: make(chan Event, 8),
		duration: framesTime(d.Len(), d.SampleRate()), tags: ReadTags(path),
	}
	if silent {
		p.playback = newPCMPlayback(d, silentOutput{rate: d.SampleRate(), channels: min(d.Channels(), 2)}, frame, p.emit)
	} else if output, selected := openPlatformOutput(device, d.SampleRate(), min(d.Channels(), 2)); output != nil {
		p.device = selected
		p.playback = newPCMPlayback(d, output, frame, p.emit)
	} else {
		p.playback = newNativePlayback(d, p.emit)
		if frame > 0 {
			p.Seek(framesTime(frame, d.SampleRate()))
		}
	}
	p.Volume(volume)
	return p, nil
}

func (p *Player) Device() string { return p.device }

func (p *Player) Duration() time.Duration { return p.duration }

// TakeTags transfers the metadata collected when opening the stream.
func (p *Player) TakeTags() TrackTags {
	tags := p.tags
	p.tags = TrackTags{}
	return tags
}

func (p *Player) emit(event Event) {
	select {
	case p.events <- event:
	case <-p.done:
	}
}

func (p *Player) Watch(fn func(Event)) {
	go func() {
		for {
			select {
			case event := <-p.events:
				fn(event)
			case <-p.done:
				return
			}
		}
	}()
}

func (p *Player) Close() {
	p.closing.Do(func() {
		close(p.done)
		p.playback.Close()
	})
}

// CloseAsync disconnects event delivery immediately and releases the output
// off the UI thread, where a stalled audio server cannot block the window.
func (p *Player) CloseAsync() {
	p.closing.Do(func() {
		close(p.done)
		if pcm, ok := p.playback.(*pcmPlayback); ok {
			pcm.requestClose()
		} else {
			go p.playback.Close()
		}
	})
}
