// Встраивание обложки (--embed-thumbnail), 1-to-1 аналог yt_dlp/postprocessor/embedthumbnail.py.
package postprocess

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// EmbedThumbnailPP скачивает обложку видео и встраивает её в медиаконтейнер через ffmpeg.
type EmbedThumbnailPP struct {
	FFmpeg *FFmpeg
	Client *utils.Client
}

// NewEmbedThumbnailPP создаёт постобработчик встраивания обложки.
func NewEmbedThumbnailPP(ff *FFmpeg, c *utils.Client) *EmbedThumbnailPP {
	return &EmbedThumbnailPP{FFmpeg: ff, Client: c}
}

// Name возвращает имя постобработчика.
func (e *EmbedThumbnailPP) Name() string { return "EmbedThumbnail" }

// EmbedThumbnailArgs строит аргументы ffmpeg для встраивания обложки в mp4/m4a/mp3/mkv.
func EmbedThumbnailArgs(mediaPath, thumbPath, outputPath string) []string {
	ext := strings.ToLower(filepath.Ext(mediaPath))
	switch ext {
	case ".mkv", ".mka":
		return []string{
			"-y", "-hide_banner", "-loglevel", "error",
			"-i", mediaPath,
			"-c", "copy",
			"-attach", thumbPath,
			"-metadata:s:t", "mimetype=image/jpeg",
			"-metadata:s:t", "filename=cover.jpg",
			outputPath,
		}
	case ".mp3":
		return []string{
			"-y", "-hide_banner", "-loglevel", "error",
			"-i", mediaPath,
			"-i", thumbPath,
			"-map", "0:0", "-map", "1:0",
			"-c", "copy",
			"-id3v2_version", "3",
			"-metadata:s:v", "title=Album cover",
			"-metadata:s:v", "comment=Cover (front)",
			outputPath,
		}
	default: // .mp4, .m4a, .mov
		return []string{
			"-y", "-hide_banner", "-loglevel", "error",
			"-i", mediaPath,
			"-i", thumbPath,
			"-map", "0", "-map", "1",
			"-c", "copy",
			"-disposition:v:1", "attached_pic",
			outputPath,
		}
	}
}

// Run скачивает info.Thumbnail во временный файл, встраивает его в filePath и удаляет временный файл.
func (e *EmbedThumbnailPP) Run(ctx context.Context, filePath string, info *model.VideoInfo) (string, []string, error) {
	if info == nil || info.Thumbnail == "" {
		return filePath, nil, nil
	}
	data, err := e.Client.GetContext(ctx, info.Thumbnail, nil)
	if err != nil {
		return filePath, nil, fmt.Errorf("скачивание обложки: %w", err)
	}
	tmpThumb := filePath + ".thumb.jpg"
	if err := os.WriteFile(tmpThumb, data, 0o644); err != nil {
		return filePath, nil, err
	}
	defer os.Remove(tmpThumb)

	ext := filepath.Ext(filePath)
	tmpOut := strings.TrimSuffix(filePath, ext) + ".thumbout" + ext
	if err := e.FFmpeg.run(ctx, EmbedThumbnailArgs(filePath, tmpThumb, tmpOut)); err != nil {
		_ = os.Remove(tmpOut)
		return filePath, nil, err
	}
	if err := os.Rename(tmpOut, filePath); err != nil {
		return filePath, nil, err
	}
	return filePath, nil, nil
}
