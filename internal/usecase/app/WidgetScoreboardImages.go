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
	widgeticons "github.com/dreamervulpi/tourney-helper/internal/widgets/icons"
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

// SaveLogoImage saves a cropped image from the editor as a logo while
// preserving the pre-edit source for future re-cropping.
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

	dir := widgetlogos.Dir()
	if err := ensureAssetOriginalFromCurrent(dir, sourceName, widgetlogos.Read); err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Logo original backup failed: %v", err))
	}

	info, err := a.saveLogoData(data, sourceName, "cropped logo", false)
	if err != nil {
		return widgetlogos.Info{}, err
	}
	if err := copyAssetOriginal(dir, sourceName, info.Name); err != nil {
		if path, pathErr := widgetlogos.Path(info.Name); pathErr == nil {
			_ = os.Remove(path)
		}
		logger.Log(entityLogger.Warning, fmt.Sprintf("Logo original copy failed: %v", err))
		return widgetlogos.Info{}, err
	}
	return info, nil
}

// SaveLogoImageWithSource saves a newly cropped logo together with the
// original imported image.
func (a *App) SaveLogoImageWithSource(dataURL, originalDataURL, sourceName string) (widgetlogos.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Logo image save failed: %v", err))
		return widgetlogos.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "logo"
	}

	originalData, err := decodeOptionalImageDataURL(originalDataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Logo original decode failed: %v", err))
		return widgetlogos.Info{}, err
	}

	info, err := a.saveLogoData(data, sourceName, "cropped logo", false)
	if err != nil {
		return widgetlogos.Info{}, err
	}

	if len(originalData) > 0 {
		if err := writeAssetOriginal(widgetlogos.Dir(), info.Name, originalData); err != nil {
			if path, pathErr := widgetlogos.Path(info.Name); pathErr == nil {
				_ = os.Remove(path)
			}
			logger.Log(entityLogger.Warning, fmt.Sprintf("Logo original save failed: %v", err))
			return widgetlogos.Info{}, err
		}
	}

	return info, nil
}

// SavePlankImage saves a cropped image from the editor as a plank while
// preserving the pre-edit source for future re-cropping.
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

	dir := widgetplanks.Dir()
	if err := ensureAssetOriginalFromCurrent(dir, sourceName, widgetplanks.Read); err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Plank original backup failed: %v", err))
	}

	info, err := a.savePlankData(data, sourceName, "cropped plank", false)
	if err != nil {
		return widgetplanks.Info{}, err
	}
	if err := copyAssetOriginal(dir, sourceName, info.Name); err != nil {
		if path, pathErr := widgetplanks.Path(info.Name); pathErr == nil {
			_ = os.Remove(path)
		}
		logger.Log(entityLogger.Warning, fmt.Sprintf("Plank original copy failed: %v", err))
		return widgetplanks.Info{}, err
	}
	return info, nil
}

// SavePlankImageWithSource saves a newly cropped plank together with the
// original imported image.
func (a *App) SavePlankImageWithSource(dataURL, originalDataURL, sourceName string) (widgetplanks.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Plank image save failed: %v", err))
		return widgetplanks.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "plank"
	}

	originalData, err := decodeOptionalImageDataURL(originalDataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Plank original decode failed: %v", err))
		return widgetplanks.Info{}, err
	}

	info, err := a.savePlankData(data, sourceName, "cropped plank", false)
	if err != nil {
		return widgetplanks.Info{}, err
	}

	if len(originalData) > 0 {
		if err := writeAssetOriginal(widgetplanks.Dir(), info.Name, originalData); err != nil {
			if path, pathErr := widgetplanks.Path(info.Name); pathErr == nil {
				_ = os.Remove(path)
			}
			logger.Log(entityLogger.Warning, fmt.Sprintf("Plank original save failed: %v", err))
			return widgetplanks.Info{}, err
		}
	}

	return info, nil
}

// SaveIconImage saves a cropped image from the editor as a reset icon while
// preserving the pre-edit source for future re-cropping.
func (a *App) SaveIconImage(dataURL, sourceName string) (widgeticons.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Icon image save failed: %v", err))
		return widgeticons.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "icon"
	}

	dir := widgeticons.Dir()
	if err := ensureAssetOriginalFromCurrent(dir, sourceName, widgeticons.Read); err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Icon original backup failed: %v", err))
	}

	info, err := a.saveIconData(data, sourceName, "cropped icon", false)
	if err != nil {
		return widgeticons.Info{}, err
	}
	if err := copyAssetOriginal(dir, sourceName, info.Name); err != nil {
		if path, pathErr := widgeticons.Path(info.Name); pathErr == nil {
			_ = os.Remove(path)
		}
		logger.Log(entityLogger.Warning, fmt.Sprintf("Icon original copy failed: %v", err))
		return widgeticons.Info{}, err
	}
	return info, nil
}

// SaveIconImageWithSource saves a newly cropped reset icon together with the
// original imported image.
func (a *App) SaveIconImageWithSource(dataURL, originalDataURL, sourceName string) (widgeticons.Info, error) {
	data, err := decodeImageDataURL(dataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Icon image save failed: %v", err))
		return widgeticons.Info{}, err
	}

	sourceName = strings.TrimSpace(sourceName)
	if sourceName == "" {
		sourceName = "icon"
	}

	originalData, err := decodeOptionalImageDataURL(originalDataURL)
	if err != nil {
		logger.Log(entityLogger.Warning, fmt.Sprintf("Icon original decode failed: %v", err))
		return widgeticons.Info{}, err
	}

	info, err := a.saveIconData(data, sourceName, "cropped icon", false)
	if err != nil {
		return widgeticons.Info{}, err
	}

	if len(originalData) > 0 {
		if err := writeAssetOriginal(widgeticons.Dir(), info.Name, originalData); err != nil {
			if path, pathErr := widgeticons.Path(info.Name); pathErr == nil {
				_ = os.Remove(path)
			}
			logger.Log(entityLogger.Warning, fmt.Sprintf("Icon original save failed: %v", err))
			return widgeticons.Info{}, err
		}
	}

	return info, nil
}

// GetLogoCropSource returns the original logo image when available, otherwise
// the currently saved logo.
func (a *App) GetLogoCropSource(name string) (string, error) {
	return loadAssetCropSource(widgetlogos.Dir(), name, widgetlogos.Read)
}

// GetPlankCropSource returns the original plank image when available, otherwise
// the currently saved plank.
func (a *App) GetPlankCropSource(name string) (string, error) {
	return loadAssetCropSource(widgetplanks.Dir(), name, widgetplanks.Read)
}

// GetIconCropSource returns the original reset icon when available, otherwise
// the currently saved icon.
func (a *App) GetIconCropSource(name string) (string, error) {
	return loadAssetCropSource(widgeticons.Dir(), name, widgeticons.Read)
}

func decodeOptionalImageDataURL(dataURL string) ([]byte, error) {
	dataURL = strings.TrimSpace(dataURL)
	if dataURL == "" {
		return nil, nil
	}

	if strings.HasPrefix(dataURL, "data:video/webm") {
		const marker = "base64,"
		index := strings.Index(dataURL, marker)
		if index < 0 {
			return nil, fmt.Errorf("invalid video data URL")
		}
		data, err := base64.StdEncoding.DecodeString(dataURL[index+len(marker):])
		if err != nil {
			return nil, fmt.Errorf("decode video data: %w", err)
		}
		if len(data) == 0 {
			return nil, fmt.Errorf("decoded video is empty")
		}
		return data, nil
	}

	return decodeImageDataURL(dataURL)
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
	if len(data) >= 4 && bytes.Equal(data[:4], []byte{0x1A, 0x45, 0xDF, 0xA3}) {
		contentType = "video/webm"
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
