package sound

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/audio"
)

type nativePlayback struct {
	player      *audio.Player
	emit        func(Event)
	off         func()
	paused      bool
	outputError func() error
}

func newNativePlayback(d *fileDecoder, emit func(Event)) *nativePlayback {
	p := &nativePlayback{player: audio.NewPlayer(d).SetPrimary(true), emit: emit, paused: true, outputError: systemOutputError}
	p.off = p.player.OnEnd(p.onEnd)
	return p
}

func systemOutputError() error {
	// Err describes the last open attempt, even after that output closed.
	if audio.OutputRate() == 0 {
		return nil
	}
	return audio.Err()
}

func (p *nativePlayback) onEnd() {
	if err := p.player.Err(); err != nil {
		slog.Error("audio decoding failed", "error", err)
		p.emit(Failed)
	} else if err := p.outputError(); err != nil {
		slog.Error("system audio output unavailable", "error", err)
		p.emit(Failed)
	} else {
		p.emit(Ended)
	}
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
