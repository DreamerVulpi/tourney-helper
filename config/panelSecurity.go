package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type PanelPasswordSettings struct {
	Enabled bool   `toml:"enabled" json:"enabled"`
	Hash    string `toml:"hash" json:"hash"`
	Version int    `toml:"version" json:"version"`
}

type PanelSecurityCfg struct {
	Secret     string                `toml:"secret" json:"-"`
	Queue      PanelPasswordSettings `toml:"queue" json:"queue"`
	Scoreboard PanelPasswordSettings `toml:"scoreboard" json:"scoreboard"`
	Bracket    PanelPasswordSettings `toml:"bracket" json:"bracket"`
}

func LoadPanelSecurity(profileName string) (PanelSecurityCfg, error) {
	var cfg PanelSecurityCfg
	path := filepath.Join(GetProfileConfigsDir(profileName), PanelSecurityFile)
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return PanelSecurityCfg{}, err
	}
	return cfg, nil
}

func SavePanelSecurity(profileName string, cfg PanelSecurityCfg) error {
	path := filepath.Join(GetProfileConfigsDir(profileName), PanelSecurityFile)
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return fmt.Errorf("encode panel security: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		return fmt.Errorf("write panel security: %w", err)
	}
	_ = os.Chmod(path, 0600)
	return nil
}
