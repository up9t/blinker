package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"sync"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
)

const (
	// the sound a break falls back to when its picked asset is gone or broken
	audioFallbackName = "solemn.ogg"

	// every sound is resampled to this, so the speaker is initialized once with one format
	audioSampleRate = beep.SampleRate(44100)
	audioBufferSize = 4410
)

// AudioService plays the builtin audio assets. It is the only place that touches the sound
// device, so a machine without one only loses the sound and never the break.
type AudioService struct {
	fsys fs.FS

	// speaker.Init fails on a machine without audio and can only be called once
	initOnce sync.Once
	initErr  error
}

func NewAudioService(fsys fs.FS) *AudioService {
	return &AudioService{fsys: fsys}
}

// Play plays the named audio asset file. An empty name plays nothing, and a name that no
// longer resolves falls back to the default sound.
func (svc *AudioService) Play(name string) error {
	if name == "" {
		return nil
	}

	streamer, format, err := svc.resolve(name)

	if err != nil {
		return err
	}

	if err := svc.startSpeaker(); err != nil {
		streamer.Close()

		return err
	}

	var play beep.Streamer = streamer

	if format.SampleRate != audioSampleRate {
		play = beep.Resample(4, format.SampleRate, audioSampleRate, streamer)
	}

	// the decoder is closed once the speaker is done pulling samples from it
	speaker.Play(beep.Seq(play, beep.Callback(func() { streamer.Close() })))

	return nil
}

// resolve decodes the named asset, falling back to the default sound so a renamed, deleted
// or broken asset never silences the end of a break.
func (svc *AudioService) resolve(name string) (beep.StreamSeekCloser, beep.Format, error) {
	streamer, format, err := svc.decode(name)

	if err == nil || name == audioFallbackName {
		return streamer, format, err
	}

	fallback, fallbackFormat, fallbackErr := svc.decode(audioFallbackName)

	if fallbackErr != nil {
		return nil, beep.Format{}, errors.Join(err, fallbackErr)
	}

	return fallback, fallbackFormat, nil
}

// decode opens one asset file by its name including the extension, the form the assets
// manager hands out. The format comes from the extension.
func (svc *AudioService) decode(name string) (beep.StreamSeekCloser, beep.Format, error) {
	// a name with a separator or a parent reference would reach outside the audio folder
	if path.Base(name) != name {
		return nil, beep.Format{}, fmt.Errorf("invalid audio asset name %q", name)
	}

	data, err := fs.ReadFile(svc.fsys, path.Join(assetsAudioDir, name))

	if err != nil {
		return nil, beep.Format{}, err
	}

	// shortcut: no opus decoder in beep, it falls back to the default sound
	switch strings.ToLower(path.Ext(name)) {
	case ".ogg":
		return vorbis.Decode(io.NopCloser(bytes.NewReader(data)))
	case ".mp3":
		return mp3.Decode(io.NopCloser(bytes.NewReader(data)))
	case ".flac":
		return flac.Decode(bytes.NewReader(data))
	case ".wav":
		return wav.Decode(bytes.NewReader(data))
	default:
		return nil, beep.Format{}, fmt.Errorf("unsupported audio format %q", path.Ext(name))
	}
}

func (svc *AudioService) startSpeaker() error {
	svc.initOnce.Do(func() {
		svc.initErr = speaker.Init(audioSampleRate, audioBufferSize)
	})

	return svc.initErr
}
