// Package config persists user settings in %APPDATA%\pwdg\settings.json.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Settings is the on-disk configuration.
type Settings struct {
	Schema              int    `json:"schema"`
	Theme               string `json:"theme"`
	Length              int    `json:"length"`
	Upper               bool   `json:"upper"`
	Lower               bool   `json:"lower"`
	Digits              bool   `json:"digits"`
	Special             bool   `json:"special"`
	SpecialChars        string `json:"special_chars"`
	ExcludeLookalikes   bool   `json:"exclude_lookalikes"`
	ClipboardTTLSeconds int    `json:"clipboard_ttl_sec"`
	HideByDefault       bool   `json:"hide_by_default"`
	StartMinimized      bool   `json:"start_minimized"`
	PrankEnabled        bool   `json:"prank_enabled"`
}

// Default returns the settings used on a fresh install.
func Default() Settings {
	return Settings{
		Schema:              1,
		Theme:               "Dark",
		Length:              12,
		Upper:               true,
		Lower:               true,
		Digits:              true,
		Special:             false,
		SpecialChars:        "!@#$%^&*()_+-",
		ExcludeLookalikes:   true,
		ClipboardTTLSeconds: 30,
		HideByDefault:       false,
		StartMinimized:      false,
		PrankEnabled:        true,
	}
}

// Dir returns the settings directory, creating it when needed.
func Dir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", errors.New("APPDATA is not set")
	}
	dir := filepath.Join(appData, "pwdg")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// Path returns the settings file path.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// Load reads the settings, returning defaults when the file is absent or broken.
func Load() Settings {
	s := Default()
	path, err := Path()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Default()
	}
	s.normalize()
	return s
}

// Save writes the settings atomically.
func (s Settings) Save() error {
	path, err := Path()
	if err != nil {
		return err
	}
	s.Schema = 1
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Settings) normalize() {
	if s.Schema == 0 {
		s.Schema = 1
	}
	if s.Length < 8 {
		s.Length = 8
	}
	if s.Length > 64 {
		s.Length = 64
	}
	if s.ClipboardTTLSeconds < 0 {
		s.ClipboardTTLSeconds = 0
	}
	if s.ClipboardTTLSeconds == 0 {
		s.ClipboardTTLSeconds = 30
	}
	if s.SpecialChars == "" {
		s.SpecialChars = "!@#$%^&*()_+-"
	}
	if s.Theme == "" {
		s.Theme = "Dark"
	}
	if !s.Upper && !s.Lower && !s.Digits && !s.Special {
		s.Upper, s.Lower, s.Digits = true, true, true
	}
}
