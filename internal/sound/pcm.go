package sound

import (
	"errors"
	"io"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

type sampleOutput interface {
	Write([]float32) error
	Latency() time.Duration
	Flush() error
	Drain() error
	Close()
}

type pcmPlayback struct {
	mu          sync.Mutex
	d           *fileDecoder
	out         sampleOutput
	emit        func(Event)
	wake        chan struct{}
	done        chan struct{}
	rate        int
	total       int64
	frame       int64
	origin      int64
	latency     time.Duration
	nextLatency time.Time
	position    atomic.Int64
	volume      atomic.Uint32
	paused      bool
	ended       bool
	failed      atomic.Bool
	closed      atomic.Bool
}

func newPCMPlayback(d *fileDecoder, out sampleOutput, frame int64, emit func(Event)) *pcmPlayback {
	p := &pcmPlayback{
		d: d, out: out, emit: emit, wake: make(chan struct{}, 1), done: make(chan struct{}),
		rate: d.SampleRate(), total: d.Len(), frame: frame, origin: frame, paused: true,
	}
	p.position.Store(int64(framesTime(frame, p.rate)))
	p.Volume(1)
	go p.run()
	return p
}

func (p *pcmPlayback) signal() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func (p *pcmPlayback) run() {
	defer close(p.done)
	defer p.out.Close()
	defer p.d.Close()
	channels := p.d.Channels()
	outChannels := min(channels, 2)
	samples := make([]float32, max(1, p.rate/100)*channels)
	for {
		p.mu.Lock()
		if p.closed.Load() {
			p.mu.Unlock()
			return
		}
		if p.paused || p.ended || p.failed.Load() {
			p.mu.Unlock()
			<-p.wake
			continue
		}
		n, err := p.d.Read(samples)
		frames := n / channels
		if frames > 0 {
			gain := math.Float32frombits(p.volume.Load())
			for i := range frames {
				for ch := range outChannels {
					samples[i*outChannels+ch] = samples[i*channels+ch] * gain
				}
			}
			if writeErr := p.out.Write(samples[:frames*outChannels]); writeErr != nil {
				err = writeErr
			} else {
				p.frame += int64(frames)
				p.updatePosition()
			}
		}
		var event Event
		switch {
		case errors.Is(err, io.EOF):
			if err = p.out.Drain(); err == nil {
				p.ended = true
				p.position.Store(int64(framesTime(p.frame, p.rate)))
				event = Ended
			} else {
				p.failed.Store(true)
				event = Failed
			}
		case err != nil || frames == 0:
			p.failed.Store(true)
			event = Failed
		}
		p.mu.Unlock()
		if event != 0 {
			p.emit(event)
		}
	}
}

func (p *pcmPlayback) updatePosition() {
	now := time.Now()
	if !now.Before(p.nextLatency) {
		p.latency = p.out.Latency()
		p.nextLatency = now.Add(100 * time.Millisecond)
	}
	position := max(framesTime(p.origin, p.rate), framesTime(p.frame, p.rate)-p.latency)
	p.position.Store(max(p.position.Load(), int64(position)))
}

func (p *pcmPlayback) resetPosition(frame int64) {
	p.frame, p.origin = frame, frame
	p.position.Store(int64(framesTime(frame, p.rate)))
	p.latency, p.nextLatency = 0, time.Time{}
}

func (p *pcmPlayback) Pause(paused bool) bool {
	p.mu.Lock()
	if p.closed.Load() || p.failed.Load() {
		p.mu.Unlock()
		return false
	}
	if p.paused == paused {
		p.mu.Unlock()
		return true
	}
	if paused && !p.ended {
		frame := int64(math.Round(time.Duration(p.position.Load()).Seconds() * float64(p.rate)))
		if err := p.out.Flush(); err != nil {
			p.mu.Unlock()
			return false
		}
		if frame != p.frame && p.d.SetPosition(frame) == nil {
			p.resetPosition(frame)
		} else {
			p.resetPosition(p.frame)
		}
	} else if !paused && p.ended && !p.seekLocked(0) {
		p.mu.Unlock()
		return false
	}
	p.paused = paused
	p.mu.Unlock()
	if !paused {
		p.emit(Started)
		p.signal()
	}
	return true
}

func seekFrame(position time.Duration, rate int, total int64) int64 {
	frame := max(0, int64(math.Round(position.Seconds()*float64(rate))))
	if total >= 0 {
		frame = min(frame, total)
	}
	// Some decoders reject seeking exactly to EOF. Let the worker finish
	// there from its final frame so the normal end-of-track event is sent.
	if total > 0 && frame == total {
		frame--
	}
	return frame
}

func (p *pcmPlayback) seekLocked(position time.Duration) bool {
	frame := seekFrame(position, p.rate, p.total)
	if err := p.out.Flush(); err != nil || p.d.SetPosition(frame) != nil {
		return false
	}
	p.resetPosition(frame)
	p.ended = false
	return true
}

func (p *pcmPlayback) Seek(position time.Duration) bool {
	p.mu.Lock()
	ok := !p.closed.Load() && !p.failed.Load() && p.seekLocked(position)
	p.mu.Unlock()
	if ok {
		p.signal()
	}
	return ok
}

func (p *pcmPlayback) Position() (time.Duration, bool) {
	return time.Duration(p.position.Load()), !p.closed.Load() && !p.failed.Load()
}

func (p *pcmPlayback) Volume(volume float32) {
	p.volume.Store(math.Float32bits(volume))
}

func (p *pcmPlayback) requestClose() {
	p.closed.Store(true)
	p.signal()
}

func (p *pcmPlayback) Close() {
	p.requestClose()
	<-p.done
}

type silentOutput struct{ rate, channels int }

func (s silentOutput) Write(samples []float32) error {
	time.Sleep(framesTime(int64(len(samples)/s.channels), s.rate))
	return nil
}

func (silentOutput) Latency() time.Duration { return 0 }
func (silentOutput) Flush() error           { return nil }
func (silentOutput) Drain() error           { return nil }
func (silentOutput) Close()                 {}
