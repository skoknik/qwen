// Перемещение итоговых файлов после скачивания (-P / --paths),
// 1-to-1 аналог yt_dlp/postprocessor/movefilesafterdownload.py.
package postprocess

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/godl/godl/internal/model"
)

// MoveFilesAfterDownloadPP переносит готовый файл в целевую директорию TargetDir
// с безопасным fallback на copy+remove при переносе между разными файловыми системами.
type MoveFilesAfterDownloadPP struct {
	TargetDir string
}

// NewMoveFilesAfterDownloadPP создаёт постобработчик переноса файлов.
func NewMoveFilesAfterDownloadPP(targetDir string) *MoveFilesAfterDownloadPP {
	return &MoveFilesAfterDownloadPP{TargetDir: targetDir}
}

// Name возвращает имя постобработчика.
func (m *MoveFilesAfterDownloadPP) Name() string { return "MoveFilesAfterDownload" }

// Run переносит filePath в m.TargetDir.
func (m *MoveFilesAfterDownloadPP) Run(_ context.Context, filePath string, _ *model.VideoInfo) (string, []string, error) {
	if m.TargetDir == "" {
		return filePath, nil, nil
	}
	if err := os.MkdirAll(m.TargetDir, 0o755); err != nil {
		return filePath, nil, err
	}
	dest := filepath.Join(m.TargetDir, filepath.Base(filePath))
	absSrc, _ := filepath.Abs(filePath)
	absDst, _ := filepath.Abs(dest)
	if absSrc == absDst {
		return filePath, nil, nil
	}
	if err := moveFileSafe(filePath, dest); err != nil {
		return filePath, nil, err
	}
	return dest, nil, nil
}

func moveFileSafe(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// Fallback для переноса между разными дисками/разделами (EXDEV).
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("открытие исходного файла: %w", err)
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("создание целевого файла: %w", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf("копирование файла: %w", err)
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(src)
}
