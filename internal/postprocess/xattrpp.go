// Запись расширенных атрибутов файла (--xattrs), 1-to-1 аналог yt_dlp/postprocessor/xattrpp.py.
package postprocess

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"

	"github.com/godl/godl/internal/model"
)

// XAttrMetadataPP записывает метаданные видео в xattr-атрибуты файловой системы
// (user.xdg.referrer.url, user.dublincore.title, user.dublincore.creator, user.dublincore.date).
type XAttrMetadataPP struct{}

// NewXAttrMetadataPP создаёт постобработчик XAttrMetadataPP.
func NewXAttrMetadataPP() *XAttrMetadataPP { return &XAttrMetadataPP{} }

// Name возвращает имя постобработчика.
func (x *XAttrMetadataPP) Name() string { return "XAttrMetadata" }

// BuildXAttrMap формирует стандартную карту xattr-ключей yt-dlp (XDG / Dublin Core).
func BuildXAttrMap(info *model.VideoInfo) map[string]string {
	out := map[string]string{}
	if info == nil {
		return out
	}
	if info.WebpageURL != "" {
		out["user.xdg.referrer.url"] = info.WebpageURL
	} else if info.URL != "" {
		out["user.xdg.referrer.url"] = info.URL
	}
	if info.Title != "" {
		out["user.dublincore.title"] = info.Title
	}
	if info.Uploader != "" {
		out["user.dublincore.creator"] = info.Uploader
	}
	if info.UploadDate != "" {
		out["user.dublincore.date"] = info.UploadDate
	}
	if info.Description != "" {
		out["user.dublincore.description"] = info.Description
	}
	return out
}

// Run записывает атрибуты на файл через системную утилиту setfattr (Linux) или xattr (macOS).
func (x *XAttrMetadataPP) Run(ctx context.Context, filePath string, info *model.VideoInfo) (string, []string, error) {
	attrs := BuildXAttrMap(info)
	if len(attrs) == 0 {
		return filePath, nil, nil
	}
	for k, v := range attrs {
		if err := setXAttr(ctx, filePath, k, v); err != nil {
			return filePath, nil, err
		}
	}
	return filePath, nil, nil
}

func setXAttr(ctx context.Context, path, key, val string) error {
	switch runtime.GOOS {
	case "darwin":
		bin, err := exec.LookPath("xattr")
		if err != nil {
			return nil
		}
		return exec.CommandContext(ctx, bin, "-w", key, val, path).Run()
	case "linux":
		bin, err := exec.LookPath("setfattr")
		if err != nil {
			return nil
		}
		return exec.CommandContext(ctx, bin, "-n", key, "-v", val, path).Run()
	default:
		return fmt.Errorf("xattrs не поддерживаются на платформе %s", runtime.GOOS)
	}
}
