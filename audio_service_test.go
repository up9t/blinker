package main

import (
	"bytes"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/wav"
)

// a fake asset folder with the real default sound, so decoding uses the same bytes the
// binary embeds, plus a generated wav for the non-ogg path
func newTestAudioFS(t *testing.T) fstest.MapFS {
	t.Helper()

	data, err := os.ReadFile("assets/audio/solemn.ogg")

	if err != nil {
		t.Fatal(err)
	}

	return fstest.MapFS{
		"assets/audio/solemn.ogg": {Data: data},
		"assets/audio/soft.ogg":   {Data: data},
		"assets/audio/broken.ogg": {Data: []byte("not an ogg file")},
		"assets/audio/track.opus": {Data: data},
		"assets/audio/tone.wav":   {Data: newTestWav(t)},
	}
}

func newTestWav(t *testing.T) []byte {
	t.Helper()

	format := beep.Format{SampleRate: 44100, NumChannels: 1, Precision: 2}
	file, err := os.CreateTemp(t.TempDir(), "tone*.wav")

	if err != nil {
		t.Fatal(err)
	}

	if err := wav.Encode(file, beep.Silence(format.SampleRate.N(time.Second/10)), format); err != nil {
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(file.Name())

	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestAudioServicePlaysNothingForAnEmptyName(t *testing.T) {
	// no speaker is touched, so this also passes on a machine without audio
	if err := NewAudioService(newTestAudioFS(t)).Play(""); err != nil {
		t.Fatal(err)
	}
}

func TestAudioServiceDecodesEachFormat(t *testing.T) {
	svc := NewAudioService(newTestAudioFS(t))

	for _, name := range []string{"soft.ogg", "tone.wav"} {
		streamer, format, err := svc.decode(name)

		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		// Len() stays 0 for ogg streams, so read samples to prove it decodes
		if n, ok := streamer.Stream(make([][2]float64, 512)); !ok || n == 0 {
			t.Fatalf("%s: expected decoded samples, got %d (%v)", name, n, streamer.Err())
		}

		if format.SampleRate != 44100 {
			t.Fatalf("%s: unexpected format %+v", name, format)
		}

		streamer.Close()
	}
}

func TestAudioServiceFallsBackOnAMissingBrokenOrUnsupportedAsset(t *testing.T) {
	svc := NewAudioService(newTestAudioFS(t))

	for _, name := range []string{"gone.ogg", "broken.ogg", "track.opus", "../outside"} {
		streamer, _, err := svc.resolve(name)

		if err != nil {
			t.Fatalf("%s: expected the default sound, got %v", name, err)
		}

		streamer.Close()
	}
}

func TestAudioServiceRejectsANameOutsideTheAudioFolder(t *testing.T) {
	if _, _, err := NewAudioService(newTestAudioFS(t)).decode("../outside"); err == nil {
		t.Fatal("expected a name with a path separator to be rejected")
	}
}

func TestAudioServiceFailsWithoutTheDefaultSound(t *testing.T) {
	svc := NewAudioService(fstest.MapFS{})

	if _, _, err := svc.resolve("gone.ogg"); err == nil {
		t.Fatal("expected an error when even the default sound is missing")
	}
}

// the fallback must be the file name the assets manager lists
func TestAudioServiceFallbackIsAListedAsset(t *testing.T) {
	fsys := newTestAudioFS(t)
	svc := NewAudioService(fsys)

	name := audioFallbackName
	data, err := fsys.ReadFile(assetsAudioDir + "/" + name)

	if err != nil {
		t.Fatalf("the fallback %q is not a shipped asset: %v", name, err)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		t.Fatalf("the fallback %q is empty", name)
	}

	if _, _, err := svc.decode(name); err != nil {
		t.Fatal(err)
	}
}
