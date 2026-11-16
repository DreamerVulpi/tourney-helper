package sounds

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
)

//go:embed *.mp3
var embedded embed.FS

const RelDir = "widgets/electronicqueue/sounds"

func Dir() string {
	return config.GetAbsPath(RelDir)
}

// Init creates the sounds directory and copies missing default sounds into it.
func Init() error {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create sounds dir %q: %w", dir, err)
	}

	entries, err := embedded.ReadDir(".")
	if err != nil {
		return fmt.Errorf("read embedded sounds: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".mp3") {
			continue
		}

		dst := filepath.Join(dir, entry.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat sound %q: %w", dst, err)
		}

		data, err := embedded.ReadFile(entry.Name())
		if err != nil {
			return fmt.Errorf("read embedded sound %q: %w", entry.Name(), err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("write sound %q: %w", dst, err)
		}
	}

	return nil
}

// Read returns the MP3 contents of a sound file.
// External files take priority so users can replace the defaults.
func Read(name string) ([]byte, error) {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." || !strings.HasSuffix(strings.ToLower(name), ".mp3") {
		return nil, fmt.Errorf("invalid sound name %q", name)
	}

	if data, err := os.ReadFile(filepath.Join(Dir(), name)); err == nil {
		return data, nil
	}

	return embedded.ReadFile(name)
}
