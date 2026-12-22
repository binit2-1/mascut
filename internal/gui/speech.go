package gui

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/wrenlyte/mascut/internal/voice"
)

// VoiceEngines lists the services that can read a script.
func (s *Service) VoiceEngines() []voice.Engine { return voice.Engines() }

// Voices lists the voices of one service.
func (s *Service) Voices(ctx context.Context, engine, language string) ([]voice.Voice, error) {
	return voice.List(ctx, engine, language)
}

// SetVoice remembers the voice used last.
func (s *Service) SetVoice(c voice.Choice) error {
	if _, err := voice.Lookup(c.Engine); err != nil {
		return err
	}
	st := s.Settings()
	st.Voice = c
	return s.SaveSettings(st)
}

func voiceSamples() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "mascut", "voices")
}

// VoiceSample makes a short recording of a voice, once, and returns the
// address the page can play it from.
func (s *Service) VoiceSample(ctx context.Context, c voice.Choice) (string, error) {
	base, err := s.MediaBase()
	if err != nil {
		return "", err
	}
	file, err := voice.Sample(ctx, c, voiceSamples())
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(base, "studio/") + "voices/" + filepath.Base(file), nil
}
