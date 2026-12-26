// Package postprocess — обёртка над ffmpeg (аналог yt_dlp/postprocessor/ffmpeg.py):
// склейка адаптивных видео+аудио потоков, извлечение аудио (-x), ремуксинг и метаданные.
package postprocess

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/godl/godl/internal/model"
)

// FFmpeg управляет вызовами внешнего бинарника ffmpeg.
type FFmpeg struct {
	BinPath string // если пусто — ищется в PATH
}

// NewFFmpeg создаёт обёртку ffmpeg.
func NewFFmpeg() *FFmpeg {
	return &FFmpeg{}
}

// ResolveBin возвращает путь к ffmpeg или ошибку, если он не установлен.
func (f *FFmpeg) ResolveBin() (string, error) {
	if f.BinPath != "" {
		return f.BinPath, nil
	}
	p, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", fmt.Errorf("ffmpeg не найден в PATH (установите ffmpeg для склейки/конвертации): %w", err)
	}
	return p, nil
}

// MergeArgs строит аргументы ffmpeg для склейки видео и аудио без перекодирования.
func MergeArgs(videoPath, audioPath, outputPath string) []string {
	return []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-i", audioPath,
		"-c", "copy",
		"-map", "0:v:0",
		"-map", "1:a:0",
		"-movflags", "+faststart",
		outputPath,
	}
}

// Merge объединяет раздельные дорожки videoPath и audioPath в outputPath.
func (f *FFmpeg) Merge(ctx context.Context, videoPath, audioPath, outputPath string) error {
	return f.run(ctx, MergeArgs(videoPath, audioPath, outputPath))
}

// ExtractAudioArgs строит аргументы ffmpeg для -x --audio-format <codec> --audio-quality <q>.
func ExtractAudioArgs(inputPath, outputPath, format, quality string) []string {
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", inputPath,
		"-vn",
	}
	if quality == "" {
		quality = "5"
	}
	switch strings.ToLower(format) {
	case "mp3":
		args = append(args, "-c:a", "libmp3lame", "-q:a", quality)
	case "opus":
		args = append(args, "-c:a", "libopus", "-b:a", "192k")
	case "flac":
		args = append(args, "-c:a", "flac")
	case "wav":
		args = append(args, "-c:a", "pcm_s16le")
	case "m4a", "aac":
		args = append(args, "-c:a", "aac", "-b:a", "192k")
	default:
		args = append(args, "-c:a", "copy")
	}
	args = append(args, outputPath)
	return args
}

// ExtractAudio извлекает аудиодорожку из inputPath в файл с расширением format.
// Возвращает путь к итоговому аудиофайлу.
func (f *FFmpeg) ExtractAudio(ctx context.Context, inputPath, format, quality string, keepOriginal bool) (string, error) {
	if format == "" || format == "best" {
		format = "mp3"
	}
	ext := "." + strings.TrimPrefix(strings.ToLower(format), ".")
	base := strings.TrimSuffix(inputPath, filepath.Ext(inputPath))
	outPath := base + ext
	if outPath == inputPath {
		outPath = base + ".extracted" + ext
	}
	if err := f.run(ctx, ExtractAudioArgs(inputPath, outPath, format, quality)); err != nil {
		return "", err
	}
	if !keepOriginal {
		_ = os.Remove(inputPath)
		if strings.HasSuffix(outPath, ".extracted"+ext) {
			finalPath := base + ext
			if err := os.Rename(outPath, finalPath); err == nil {
				outPath = finalPath
			}
		}
	}
	return outPath, nil
}

// Remux переупаковывает контейнер без перекодирования (--remux-video).
func (f *FFmpeg) Remux(ctx context.Context, inputPath, targetExt string) (string, error) {
	ext := "." + strings.TrimPrefix(strings.ToLower(targetExt), ".")
	if strings.EqualFold(filepath.Ext(inputPath), ext) {
		return inputPath, nil
	}
	outPath := strings.TrimSuffix(inputPath, filepath.Ext(inputPath)) + ext
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", inputPath,
		"-c", "copy",
		outPath,
	}
	if err := f.run(ctx, args); err != nil {
		return "", err
	}
	_ = os.Remove(inputPath)
	return outPath, nil
}

// MetadataArgs строит аргументы ffmpeg для записи метаданных (title, artist, date, comment).
func MetadataArgs(inputPath, outputPath string, info *model.VideoInfo) []string {
	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", inputPath,
		"-c", "copy",
	}
	if info != nil {
		if info.Title != "" {
			args = append(args, "-metadata", "title="+info.Title)
		}
		if info.Uploader != "" {
			args = append(args, "-metadata", "artist="+info.Uploader)
		}
		if info.UploadDate != "" {
			args = append(args, "-metadata", "date="+info.UploadDate)
		}
		if info.URL != "" {
			args = append(args, "-metadata", "comment="+info.URL)
		}
	}
	args = append(args, outputPath)
	return args
}

// EmbedMetadata записывает метаданные VideoInfo в медиафайл на месте (--add-metadata).
func (f *FFmpeg) EmbedMetadata(ctx context.Context, mediaPath string, info *model.VideoInfo) error {
	ext := filepath.Ext(mediaPath)
	tmpPath := strings.TrimSuffix(mediaPath, ext) + ".meta" + ext
	if err := f.run(ctx, MetadataArgs(mediaPath, tmpPath, info)); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, mediaPath)
}

func (f *FFmpeg) run(ctx context.Context, args []string) error {
	bin, err := f.ResolveBin()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("ffmpeg: %s: %w", msg, err)
		}
		return fmt.Errorf("ffmpeg: %w", err)
	}
	return nil
}
