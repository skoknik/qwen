// Загрузчик RTMP / RTMPE потоков через rtmpdump или ffmpeg (1-to-1 аналог yt_dlp/downloader/rtmp.py).
package downloader

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RTMPOpts задаёт специфичные параметры протокола RTMP (аналог rtmp_* полей info_dict).
type RTMPOpts struct {
	App       string
	PlayPath  string
	PageURL   string
	SwfURL    string
	Live      bool
	Resume    bool
}

// BuildRTMPDumpArgs формирует аргументы запуска rtmpdump.
func BuildRTMPDumpArgs(rawURL, dest string, o *RTMPOpts) []string {
	args := []string{"-r", rawURL, "-o", dest}
	if o != nil {
		if o.App != "" {
			args = append(args, "-a", o.App)
		}
		if o.PlayPath != "" {
			args = append(args, "-y", o.PlayPath)
		}
		if o.PageURL != "" {
			args = append(args, "-p", o.PageURL)
		}
		if o.SwfURL != "" {
			args = append(args, "-W", o.SwfURL)
		}
		if o.Live {
			args = append(args, "--live")
		}
		if o.Resume {
			args = append(args, "--resume")
		}
	}
	return args
}

// DownloadRTMP скачивает RTMP-поток через rtmpdump (с автоматическим fallback на ffmpeg).
func (d *Downloader) DownloadRTMP(ctx context.Context, rawURL, dest string, rtmpOpts *RTMPOpts) (int64, error) {
	if bin, err := exec.LookPath("rtmpdump"); err == nil {
		cmd := exec.CommandContext(ctx, bin, BuildRTMPDumpArgs(rawURL, dest, rtmpOpts)...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return 0, fmt.Errorf("rtmpdump: %s: %w", strings.TrimSpace(stderr.String()), err)
		}
		if fi, err := os.Stat(dest); err == nil {
			return fi.Size(), nil
		}
		return 0, nil
	}
	ext := NewExternal("ffmpeg", nil)
	return ext.DownloadFile(ctx, rawURL, dest, nil)
}
