package application

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	entityLogger "github.com/dreamervulpi/tourney-helper/internal/entity/logger"
	"github.com/dreamervulpi/tourney-helper/internal/usecase/logger"
	widgetlogos "github.com/dreamervulpi/tourney-helper/internal/widgets/logos"
	widgetplanks "github.com/dreamervulpi/tourney-helper/internal/widgets/planks"
)

const maxEditableImageSize = 25 << 20 // 25 MB

// LoadImageDataURL loads an image from a URL or local path and returns a data URL
// so it can be edited in the browser (crop/zoom) before being saved.
func (a *App) LoadImageDataURL(source string) (string, error) {
	source = strings.TrimSpace(source)
	logger.Log(entityLogger.Info, "Loading image for editor: "+source)

	if source == "" {
		err := fmt.Errorf("image source is empty")
		logger.Log(entityLogger.Warning, err.Error())
		return "", err
	}

	if strings.HasPrefix(source, "data:image/") || strings.HasPrefix(source, "data:video/webm") {
		return source, nil
	}

	var data []byte
	var err error

	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Get(source)
		if err != nil {
			logger.Log(entityLogger.Warning, fmt.Sprintf("Image download failed: %v", err))
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			err := fmt.Errorf("image download failed with status %s", resp.Status)
			logger.Log(entityLogger.Warning, err.Error())
			return "", err
		}

		data, err = io.ReadAll(io.LimitReader(resp.Body, maxEditableImageSize+1))
		if err != nil {
			logger.Log(entityLogger.Warning, fmt.Sprintf("Image download read failed: %v", err))
			return "", err
		}
	} else {
		data, err = os.ReadFile(source)
		if err != nil {
			logger.Log(entityLogger.Warning, fmt.Sprintf("Image file read failed: %v", err))
			return "", err
		}
	}

	if len(data) > maxEditableImageSize {
		err := fmt.Errorf("image is too large (max %d MB)", maxEditableImageSize>>20)
		logger.Log(entityLogger.Warning, err.Error())
		return "", err
	}

	return mediaDataURL(data, source)
}

// SaveLogoImage saves a cropped image from the editor as a logo.
func (a *App) SaveLogoImage(dataURL, sourceName string) (widgetlogos.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Logo image save failed: %v", err))
		return widgetlogos.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "logo"
	}

	return a.saveLogoData(data, sourceName, "cropped logo", false)
}

// SavePlankImage saves a cropped image from the editor as a plank.
func (a *App) SavePlankImage(dataURL, sourceName string) (widgetplanks.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Plank image save failed: %v", err))
		return widgetplanks.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "plank"
	}

	return a.savePlankData(data, sourceName, "cropped plank", false)
}

func decodeImageDataURL(dataURL string) ([]byte, error) {
	const marker = "base64,"
	dataURL = strings.TrimSpace(dataURL)
	if !strings.HasPrefix(dataURL, "data:image/") {
		return nil, fmt.Errorf("invalid image data URL")
	}

	index := strings.Index(dataURL, marker)
	if index < 0 {
		return nil, fmt.Errorf("invalid image data URL")
	}

	data, err := base64.StdEncoding.DecodeString(dataURL[index+len(marker):])
	if err != nil {
		return nil, fmt.Errorf("decode image data: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("decoded image is empty")
	}

	return data, nil
}

func mediaDataURL(data []byte, source string) (string, error) {
	contentType := http.DetectContentType(data)

	switch sourceExtension(source) {
	case ".svg":
		if !strings.HasPrefix(contentType, "image/") {
			contentType = "image/svg+xml"
		}
	case ".avif":
		if !strings.HasPrefix(contentType, "image/") {
			contentType = "image/avif"
		}
	case ".webm":
		if contentType == "application/octet-stream" {
			contentType = "video/webm"
		}
	}

	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("<svg")) ||
		(bytes.HasPrefix(trimmed, []byte("<?xml")) && bytes.Contains(trimmed, []byte("<svg"))) {
		contentType = "image/svg+xml"
	}
	if len(data) >= 12 && string(data[4:8]) == "ftyp" {
		brand := string(data[8:12])
		if brand == "avif" || brand == "avis" {
			contentType = "image/avif"
		}
	}

	if !strings.HasPrefix(contentType, "image/") && contentType != "video/webm" {
		return "", fmt.Errorf("unsupported image or video type: %s", contentType)
	}

	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func sourceExtension(source string) string {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		if parsed, err := url.Parse(source); err == nil {
			return strings.ToLower(filepath.Ext(parsed.Path))
		}
	}
	return strings.ToLower(filepath.Ext(source))
}
