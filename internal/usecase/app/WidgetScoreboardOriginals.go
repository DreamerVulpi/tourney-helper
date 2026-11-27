package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const assetOriginalsDirName = "originals"

func assetOriginalPath(dir, name string) (string, error) {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." || name == string(os.PathSeparator) {
		return "", fmt.Errorf("invalid asset name %q", name)
	}
	return filepath.Join(dir, assetOriginalsDirName, name+".orig"), nil
}

func writeAssetOriginal(dir, name string, data []byte) error {
	path, err := assetOriginalPath(dir, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func readAssetOriginal(dir, name string) ([]byte, error) {
	path, err := assetOriginalPath(dir, name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func removeAssetOriginal(dir, name string) error {
	path, err := assetOriginalPath(dir, name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func ensureAssetOriginalFromCurrent(
	dir string,
	name string,
	readCurrent func(string) ([]byte, error),
) error {
	path, err := assetOriginalPath(dir, name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	data, err := readCurrent(name)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return writeAssetOriginal(dir, name, data)
}

func copyAssetOriginal(dir, fromName, toName string) error {
	fromName = filepath.Base(strings.TrimSpace(fromName))
	toName = filepath.Base(strings.TrimSpace(toName))
	if fromName == "" || fromName == "." || toName == "" || toName == "." {
		return nil
	}
	if fromName == toName {
		return nil
	}

	data, err := readAssetOriginal(dir, fromName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return writeAssetOriginal(dir, toName, data)
}

func moveAssetOriginal(dir, fromName, toName string) error {
	if filepath.Base(strings.TrimSpace(fromName)) == filepath.Base(strings.TrimSpace(toName)) {
		return nil
	}
	if err := copyAssetOriginal(dir, fromName, toName); err != nil {
		return err
	}
	return removeAssetOriginal(dir, fromName)
}

func loadAssetCropSource(
	dir string,
	name string,
	readCurrent func(string) ([]byte, error),
) (string, error) {
	name = filepath.Base(strings.TrimSpace(name))
	if name == "" || name == "." {
		return "", fmt.Errorf("invalid asset name %q", name)
	}

	data, err := readAssetOriginal(dir, name)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", err
		}
		data, err = readCurrent(name)
		if err != nil {
			return "", err
		}
	}

	return mediaDataURL(data, name)
}
