package sound

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/aac"
	_ "github.com/egoist/mygo/audio/flac"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/mp4"
	_ "github.com/egoist/mygo/audio/vorbis"
)

type fileDecoder struct {
	audio.Decoder
	file *os.File
}

func (d *fileDecoder) Close() error { return d.file.Close() }

func openLocalAudio(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("无法打开音频文件: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("音频路径必须是本地文件")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("无法打开音频文件: %w", err)
	}
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		file.Close()
		return nil, errors.New("音频路径必须是本地文件")
	}
	return file, nil
}

func openDecoder(path string) (*fileDecoder, error) {
	file, err := openLocalAudio(path)
	if err != nil {
		return nil, err
	}
	d, _, err := audio.NewDecoder(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("无法解码此音频文件: %w", err)
	}
	if d.SampleRate() <= 0 || d.SampleRate() > 768000 || d.Channels() <= 0 || d.Channels() > 32 {
		file.Close()
		return nil, errors.New("音频文件的采样率或声道数无效")
	}
	return &fileDecoder{Decoder: d, file: file}, nil
}

func framesTime(frames int64, rate int) time.Duration {
	if frames <= 0 || rate <= 0 {
		return 0
	}
	return time.Duration(float64(frames) * float64(time.Second) / float64(rate))
}

// TrackDuration reads the decoder's frame count without opening an output.
func TrackDuration(path string) time.Duration {
	d, err := openDecoder(path)
	if err != nil {
		return 0
	}
	defer d.Close()
	return framesTime(d.Len(), d.SampleRate())
}
