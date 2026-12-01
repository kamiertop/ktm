package sound

import (
	"time"

	"github.com/egoist/mygo/audio"
)

type nativePlayback struct {
	player *audio.Player
	emit   func(Event)
	off    func()
	paused bool
}

func newNativePlayback(d *fileDecoder, emit func(Event)) *nativePlayback {
	p := &nativePlayback{player: audio.NewPlayer(d), emit: emit, paused: true}
	p.off = p.player.OnEnd(func() { emit(Ended) })
	return p
}

func (p *nativePlayback) Pause(paused bool) bool {
	if p.paused == paused {
		return true
	}
	p.paused = paused
	if paused {
		p.player.Pause()
	} else {
		p.player.Play()
		p.emit(Started)
	}
	return true
}

func (p *nativePlayback) Seek(position time.Duration) bool {
	p.player.Seek(position)
	if !p.paused && !p.player.Playing() {
		p.player.Play()
	}
	return true
}

func (p *nativePlayback) Position() (time.Duration, bool) {
	return p.player.Position(), true
}

func (p *nativePlayback) Volume(v float32) {
	p.player.SetVolume(float64(v))
}

func (p *nativePlayback) Close() {
	p.off()
	p.player.Close()
}
