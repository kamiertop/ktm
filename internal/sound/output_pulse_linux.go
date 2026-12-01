//go:build !android

package sound

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

type pulseSampleSpec struct {
	format   int32
	rate     uint32
	channels uint8
}

type pulseBufferAttr struct {
	maxLength, targetLength, preBuffer, minRequest, fragmentSize uint32
}

type pulseOutputAPI struct {
	newStream func(uintptr, string, int32, *byte, string, *pulseSampleSpec, uintptr, *pulseBufferAttr, *int32) uintptr
	write     func(uintptr, *float32, uintptr, *int32) int32
	latency   func(uintptr, *int32) uint64
	flush     func(uintptr, *int32) int32
	drain     func(uintptr, *int32) int32
	free      func(uintptr)
}

var loadPulseOutput = sync.OnceValues(func() (*pulseOutputAPI, error) {
	lib, err := purego.Dlopen("libpulse-simple.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	api := &pulseOutputAPI{}
	for _, binding := range []struct {
		target any
		name   string
	}{
		{&api.newStream, "pa_simple_new"},
		{&api.write, "pa_simple_write"},
		{&api.latency, "pa_simple_get_latency"},
		{&api.flush, "pa_simple_flush"},
		{&api.drain, "pa_simple_drain"},
		{&api.free, "pa_simple_free"},
	} {
		address, err := purego.Dlsym(lib, binding.name)
		if err != nil {
			return nil, err
		}
		purego.RegisterFunc(binding.target, address)
	}
	return api, nil
})

type pulseOutput struct {
	api    *pulseOutputAPI
	stream uintptr
}

func openPlatformOutput(device string, rate, channels int) (sampleOutput, string) {
	api, err := loadPulseOutput()
	if err != nil {
		return nil, ""
	}
	if device != "auto" && device != "" {
		var selected *pulseOutput
		err := usePulseSink(device, func(sink string) error {
			var err error
			selected, err = openPulseOutput(api, sink, rate, channels)
			return err
		})
		if err == nil {
			return selected, device
		}
		slog.Debug("open selected PulseAudio stream", "device", device, "error", err)
	}
	output, err := openPulseOutput(api, "", rate, channels)
	if err != nil {
		slog.Debug("open default PulseAudio stream", "error", err)
		return nil, ""
	}
	return output, ""
}

func openPulseOutput(api *pulseOutputAPI, sink string, rate, channels int) (*pulseOutput, error) {
	const (
		pulsePlayback = 1
		pulseFloatLE  = 5
		serverDefault = ^uint32(0)
	)
	var device *byte
	if sink != "" {
		deviceName := append([]byte(sink), 0)
		device = &deviceName[0]
	}
	spec := pulseSampleSpec{format: pulseFloatLE, rate: uint32(rate), channels: uint8(channels)}
	attr := pulseBufferAttr{
		maxLength: serverDefault, targetLength: uint32(max(1, rate*60/1000) * channels * 4),
		preBuffer: serverDefault, minRequest: serverDefault, fragmentSize: serverDefault,
	}
	var code int32
	stream := api.newStream(0, "KTM", pulsePlayback, device, "音乐播放", &spec, 0, &attr, &code)
	if stream == 0 {
		return nil, fmt.Errorf("PulseAudio 打开输出失败 (%d)", code)
	}
	return &pulseOutput{api, stream}, nil
}

func (p *pulseOutput) Write(samples []float32) error {
	var code int32
	if p.api.write(p.stream, &samples[0], uintptr(len(samples))*4, &code) < 0 {
		return fmt.Errorf("PulseAudio 写入失败 (%d)", code)
	}
	return nil
}

func (p *pulseOutput) Latency() time.Duration {
	var code int32
	micros := p.api.latency(p.stream, &code)
	if micros == ^uint64(0) {
		return 0
	}
	return time.Duration(micros) * time.Microsecond
}

func (p *pulseOutput) Flush() error {
	var code int32
	if p.api.flush(p.stream, &code) < 0 {
		return fmt.Errorf("PulseAudio 清空缓冲失败 (%d)", code)
	}
	return nil
}

func (p *pulseOutput) Drain() error {
	var code int32
	if p.api.drain(p.stream, &code) < 0 {
		return fmt.Errorf("PulseAudio 播放结束失败 (%d)", code)
	}
	return nil
}

func (p *pulseOutput) Close() {
	p.api.free(p.stream)
}
