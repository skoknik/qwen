// Package downloader — скачивание HTTP и HLS-потоков с прогрессом, .part, resume и лимитом скорости.
package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/godl/godl/internal/utils"
)

// Downloader конфигурирует процесс скачивания.
type Downloader struct {
	Client              *utils.Client
	Quiet               bool
	NoResume            bool
	RateLimit           int64 // байт/сек (0 = без ограничения)
	ConcurrentFragments int   // для HLS (-N)
}

// New создаёт загрузчик.
func New(c *utils.Client) *Downloader {
	return &Downloader{
		Client:              c,
		ConcurrentFragments: 4,
	}
}

// ProgressFn вызывается на каждое обновление прогресса.
type ProgressFn func(done, total int64, speed float64)

// Download качает rawURL в dest с поддержкой .part и HTTP Range resume.
func (d *Downloader) Download(rawURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	return d.DownloadContext(context.Background(), rawURL, dest, headers, onProgress)
}

// DownloadContext качает rawURL в dest с поддержкой context.Context, Range resume и RateLimit.
func (d *Downloader) DownloadContext(ctx context.Context, rawURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}

	partPath := dest + ".part"
	var startPos int64
	if fi, err := os.Stat(partPath); err == nil && !d.NoResume {
		startPos = fi.Size()
	}

	flags := os.O_CREATE | os.O_WRONLY
	if startPos > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	reqHeaders := map[string]string{}
	if startPos > 0 {
		reqHeaders["Range"] = fmt.Sprintf("bytes=%d-", startPos)
	}
	for k, v := range headers {
		reqHeaders[k] = v
	}

	resp, err := d.Client.Do(rawURL, &utils.RequestOpts{Ctx: ctx, Headers: reqHeaders})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && startPos > 0 {
		if err := f.Close(); err != nil {
			return startPos, err
		}
		if err := os.Rename(partPath, dest); err != nil {
			return startPos, err
		}
		return startPos, nil
	}
	if resp.StatusCode >= 400 {
		return 0, fmt.Errorf("HTTP %d при скачивании", resp.StatusCode)
	}

	// Сервер не поддержал Range — начинаем заново.
	if startPos > 0 && resp.StatusCode != http.StatusPartialContent {
		startPos = 0
		if err := f.Truncate(0); err != nil {
			return 0, err
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return 0, err
		}
	}

	total := resp.ContentLength
	if total >= 0 {
		total += startPos
	}

	buf := make([]byte, 256*1024)
	done := startPos
	start := time.Now()
	lastPrint := time.Time{}

	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return done, werr
			}
			done += int64(n)

			// Ограничение скорости (--limit-rate)
			if d.RateLimit > 0 {
				downloaded := done - startPos
				expected := time.Duration(float64(downloaded) / float64(d.RateLimit) * float64(time.Second))
				if wait := expected - time.Since(start); wait > 0 {
					timer := time.NewTimer(wait)
					select {
					case <-ctx.Done():
						timer.Stop()
						return done, ctx.Err()
					case <-timer.C:
					}
				}
			}

			if onProgress != nil && time.Since(lastPrint) > 100*time.Millisecond {
				elapsed := time.Since(start).Seconds()
				if elapsed < 0.001 {
					elapsed = 0.001
				}
				speed := float64(done-startPos) / elapsed
				onProgress(done, total, speed)
				lastPrint = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return done, fmt.Errorf("обрыв соединения (%.1f%% скачано, файл сохранён как %s): %w",
				percent(done, total), partPath, rerr)
		}
	}

	if err := f.Close(); err != nil {
		return done, err
	}
	if err := os.Rename(partPath, dest); err != nil {
		return done, err
	}
	return done, nil
}

// PrintProgress печатает строку прогресса в stdout (\r).
func PrintProgress(done, total int64, speed float64) {
	bar := ""
	pct := 0.0
	if total > 0 {
		pct = float64(done) / float64(total) * 100
		filled := int(pct / 100 * 30)
		if filled > 30 {
			filled = 30
		}
		if filled < 0 {
			filled = 0
		}
		bar = "[" + strings.Repeat("=", filled) + strings.Repeat(" ", 30-filled) + "]"
	} else {
		bar = "[" + HumanSize(done) + "]"
	}
	fmt.Printf("\r%-32s %6.1f%%  %8s/s   ", bar, pct, HumanSize(int64(speed)))
}

// FinishProgress завершает строку прогресса.
func FinishProgress(dest string, size int64) {
	fmt.Printf("\r%s 100%%  готово: %s (%s)\n", strings.Repeat("=", 32), dest, HumanSize(size))
}

// HumanSize форматирует размер в человекочитаемый вид.
func HumanSize(b int64) string {
	f := float64(b)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB"} {
		if f < 1024 || unit == "TiB" {
			return fmt.Sprintf("%.1f %s", f, unit)
		}
		f /= 1024
	}
	return fmt.Sprintf("%d B", b)
}

func percent(done, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(done) / float64(total) * 100
}

// SanitizeFileName очищает имя файла от недопустимых символов.
func SanitizeFileName(name string) string {
	return utils.SanitizeFileName(name)
}

// EnsureExt добавляет расширение, если его нет.
func EnsureExt(name, ext string) string {
	if filepath.Ext(name) == "" {
		return name + ext
	}
	return name
}
