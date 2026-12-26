// Внешние загрузчики (--downloader aria2c|curl|wget|ffmpeg|axel),
// 1-to-1 аналог yt_dlp/downloader/external.py.
package downloader

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// ExternalDownloader делегирует скачивание внешней утилите (aria2c, curl, wget, ffmpeg).
type ExternalDownloader struct {
	Tool      string   // имя или путь: aria2c, curl, wget, ffmpeg
	ExtraArgs []string // дополнительные аргументы (--downloader-args)
}

// NewExternal создаёт обёртку внешнего загрузчика.
func NewExternal(tool string, extraArgs []string) *ExternalDownloader {
	return &ExternalDownloader{
		Tool:      strings.TrimSpace(tool),
		ExtraArgs: extraArgs,
	}
}

// Name возвращает каноническое имя загрузчика.
func (e *ExternalDownloader) Name() string {
	return strings.ToLower(filepath.Base(e.Tool))
}

// BuildArgs формирует аргументы командной строки для выбранного внешнего загрузчика.
func (e *ExternalDownloader) BuildArgs(rawURL, dest string, headers map[string]string, rateLimit int64) ([]string, error) {
	// Детерминированный порядок заголовков для воспроизводимости и тестов.
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var args []string
	switch e.Name() {
	case "aria2c", "aria2":
		args = append(args, "-c", "--console-log-level=warn", "--summary-interval=0",
			"--download-result=hide", "--file-allocation=none", "-x16", "-j16", "-s16")
		if rateLimit > 0 {
			args = append(args, fmt.Sprintf("--max-download-limit=%d", rateLimit))
		}
		for _, k := range keys {
			args = append(args, "--header", fmt.Sprintf("%s: %s", k, headers[k]))
		}
		args = append(args, "-d", filepath.Dir(dest), "-o", filepath.Base(dest))
		args = append(args, e.ExtraArgs...)
		args = append(args, rawURL)
	case "curl":
		args = append(args, "-L", "-C", "-", "-o", dest)
		if rateLimit > 0 {
			args = append(args, "--limit-rate", fmt.Sprintf("%d", rateLimit))
		}
		for _, k := range keys {
			args = append(args, "-H", fmt.Sprintf("%s: %s", k, headers[k]))
		}
		args = append(args, e.ExtraArgs...)
		args = append(args, rawURL)
	case "wget":
		args = append(args, "-c", "-O", dest)
		if rateLimit > 0 {
			args = append(args, fmt.Sprintf("--limit-rate=%d", rateLimit))
		}
		for _, k := range keys {
			args = append(args, "--header", fmt.Sprintf("%s: %s", k, headers[k]))
		}
		args = append(args, e.ExtraArgs...)
		args = append(args, rawURL)
	case "ffmpeg":
		args = append(args, "-y", "-hide_banner", "-loglevel", "warning")
		if len(keys) > 0 {
			var sb strings.Builder
			for _, k := range keys {
				sb.WriteString(k)
				sb.WriteString(": ")
				sb.WriteString(headers[k])
				sb.WriteString("\r\n")
			}
			args = append(args, "-headers", sb.String())
		}
		args = append(args, "-i", rawURL, "-c", "copy")
		args = append(args, e.ExtraArgs...)
		args = append(args, dest)
	default:
		return nil, fmt.Errorf("неподдерживаемый внешний загрузчик: %q (поддерживаются aria2c, curl, wget, ffmpeg)", e.Tool)
	}
	return args, nil
}

// DownloadFile реализует FileDownloader через запуск внешнего процесса.
func (e *ExternalDownloader) DownloadFile(ctx context.Context, rawURL, dest string, opts *DownloadOpts) (int64, error) {
	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	var headers map[string]string
	var rateLimit int64
	if opts != nil {
		headers = opts.Headers
		rateLimit = opts.RateLimit
	}
	args, err := e.BuildArgs(rawURL, dest, headers, rateLimit)
	if err != nil {
		return 0, err
	}
	bin := e.Tool
	if bin == "aria2" {
		bin = "aria2c"
	}
	resolved, err := exec.LookPath(bin)
	if err != nil {
		return 0, fmt.Errorf("внешний загрузчик %q не найден в PATH: %w", bin, err)
	}
	cmd := exec.CommandContext(ctx, resolved, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return 0, fmt.Errorf("%s: %s: %w", e.Name(), msg, err)
		}
		return 0, fmt.Errorf("%s: %w", e.Name(), err)
	}
	fi, err := os.Stat(dest)
	if err != nil {
		return 0, nil
	}
	return fi.Size(), nil
}
