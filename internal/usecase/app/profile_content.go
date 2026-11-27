package application

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dreamervulpi/tourney-helper/config"
)

type profileContentFile struct {
	absPath     string
	archiveName string
}

func addSelectedWidgetContent(zipWriter *zip.Writer, profileName string) error {
	files, err := collectSelectedWidgetContent(profileName)
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := addFileToZip(zipWriter, file.absPath, file.archiveName); err != nil {
			return err
		}
	}

	return nil
}

func collectSelectedWidgetContent(profileName string) ([]profileContentFile, error) {
	cfg, err := config.LoadWidgets(profileName)
	if err != nil {
		return nil, fmt.Errorf("load widgets config: %w", err)
	}

	root := config.GetAbsPath(widgetsContentDir)
	seen := make(map[string]struct{})
	var files []profileContentFile

	addRel := func(subDir, relName string) {
		relName = filepath.Clean(filepath.FromSlash(strings.TrimSpace(relName)))
		if relName == "" || relName == "." || filepath.IsAbs(relName) ||
			relName == ".." || strings.HasPrefix(relName, ".."+string(os.PathSeparator)) {
			return
		}

		relPath := filepath.Join(subDir, relName)
		absPath := filepath.Join(root, relPath)

		info, err := os.Stat(absPath)
		if err != nil || info.IsDir() {
			return
		}
		if _, exists := seen[absPath]; exists {
			return
		}

		seen[absPath] = struct{}{}
		files = append(files, profileContentFile{
			absPath:     absPath,
			archiveName: filepath.ToSlash(filepath.Join(widgetsContentDir, relPath)),
		})
	}

	add := func(subDir, name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		addRel(subDir, filepath.Base(name))
	}

	addOriginal := func(subDir, name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		addRel(
			subDir,
			filepath.Join(assetOriginalsDirName, filepath.Base(name)+".orig"),
		)
	}

	addAsset := func(subDir, name string) {
		add(subDir, name)
		addOriginal(subDir, name)
	}

	addTheme := func(subDir, theme string) {
		theme = strings.TrimSpace(theme)
		if theme == "" {
			return
		}

		theme = strings.TrimSuffix(filepath.Base(theme), ".css")
		add(subDir, theme+".css")
	}

	brackets := append([]config.WidgetBracket{}, cfg.BracketSlots...)
	brackets = append(brackets, cfg.Bracket)
	for _, bracket := range brackets {
		addTheme("bracket/themes", bracket.Theme)
	}

	scoreboards := append([]config.WidgetScoreboard{}, cfg.ScoreboardSlots...)
	scoreboards = append(scoreboards, cfg.Scoreboard)
	for _, scoreboard := range scoreboards {
		addTheme("scoreboard/themes", scoreboard.Theme)
		addAsset("scoreboard/planks", scoreboard.TitlePlateImage)
		addAsset("scoreboard/planks", scoreboard.FormatPlateImage)
		addAsset("scoreboard/planks", scoreboard.PlateBackdropImage)

		for _, side := range []config.Side{scoreboard.P1, scoreboard.P2} {
			addAsset("scoreboard/logos", side.LogoPath)
			addAsset("scoreboard/planks", side.PlateImage)
			addAsset("scoreboard/icons", side.ResetIcon)

			if strings.TrimSpace(side.Flag) != "" {
				add("scoreboard/flags", side.Flag+".png")
			}
		}
	}

	addTheme("electronicqueue/themes", cfg.ElectronicQueue.Theme)

	return files, nil
}

func addFileToZip(zipWriter *zip.Writer, absPath, archiveName string) error {
	file, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = filepath.ToSlash(archiveName)
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	if _, err := io.Copy(writer, file); err != nil {
		return err
	}

	return nil
}
