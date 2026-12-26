package downloader

import (
	"strings"
	"testing"
)

func TestExternalDownloaderBuildArgs(t *testing.T) {
	hdrs := map[string]string{"Referer": "https://example.com/"}

	aria := NewExternal("aria2c", nil)
	args, err := aria.BuildArgs("https://cdn.example.com/v.mp4", "/tmp/out.mp4", hdrs, 1024*1024)
	if err != nil {
		t.Fatalf("aria2c BuildArgs: %v", err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--max-download-limit=1048576") || !strings.Contains(joined, "-o out.mp4") {
		t.Fatalf("неожиданные аргументы aria2c: %s", joined)
	}

	curl := NewExternal("curl", []string{"--silent"})
	args, err = curl.BuildArgs("https://cdn.example.com/v.mp4", "/tmp/out.mp4", hdrs, 0)
	if err != nil {
		t.Fatalf("curl BuildArgs: %v", err)
	}
	joined = strings.Join(args, " ")
	if !strings.Contains(joined, "-H Referer: https://example.com/") || !strings.Contains(joined, "--silent") {
		t.Fatalf("неожиданные аргументы curl: %s", joined)
	}

	bad := NewExternal("unknown-dl", nil)
	if _, err := bad.BuildArgs("https://example.com/a", "a.mp4", nil, 0); err == nil {
		t.Fatal("ожидалась ошибка для неизвестного загрузчика")
	}
}

func TestDetectProtocolAndFormatETA(t *testing.T) {
	if got := DetectProtocol("https://cdn.example.com/live/index.m3u8?token=1", ""); got != "m3u8" {
		t.Fatalf("DetectProtocol m3u8 = %q", got)
	}
	if got := DetectProtocol("https://cdn.example.com/manifest.mpd", ""); got != "dash" {
		t.Fatalf("DetectProtocol dash = %q", got)
	}
	if got := FormatETA(1000, 100); got != "00:10" {
		t.Fatalf("FormatETA = %q, want 00:10", got)
	}
	if got := FormatETA(366100, 100); got != "01:01:01" {
		t.Fatalf("FormatETA = %q, want 01:01:01", got)
	}
}
