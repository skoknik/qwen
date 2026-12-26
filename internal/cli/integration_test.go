package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godl/godl/internal/cookies"
	"github.com/godl/godl/internal/model"
	cfgopts "github.com/godl/godl/internal/options"
	"github.com/godl/godl/internal/selector"
	"github.com/godl/godl/internal/utils"
)

func captureStdout(t *testing.T, fn func() int) (int, string) {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	code := fn()
	_ = w.Close()
	os.Stdout = orig
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	return code, buf.String()
}

func TestCLIVersionAndListExtractors(t *testing.T) {
	code, out := captureStdout(t, func() int {
		return Run([]string{"--ignore-config", "--version"})
	})
	if code != 0 || !strings.Contains(out, "godl") {
		t.Fatalf("unexpected --version result: code=%d out=%q", code, out)
	}

	code, out = captureStdout(t, func() int {
		return Run([]string{"--ignore-config", "--list-extractors"})
	})
	if code != 0 || !strings.Contains(out, "youtube") || !strings.Contains(out, "generic") {
		t.Fatalf("unexpected --list-extractors result: code=%d len=%d", code, len(out))
	}
}

func TestCLICompletionFlag(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish"} {
		code, out := captureStdout(t, func() int {
			return Run([]string{"--ignore-config", "--completion", sh})
		})
		if code != 0 || !strings.Contains(out, "godl") {
			t.Fatalf("--completion %s failed: code=%d len=%d", sh, code, len(out))
		}
	}
	if code := Run([]string{"--ignore-config", "--completion", "invalid_shell"}); code == 0 {
		t.Fatalf("expected non-zero exit code for invalid shell")
	}
}

func TestCLIConfigLocationsPrependsFlags(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "godl.conf")
	if err := os.WriteFile(cfgPath, []byte("# test config\n--version\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out := captureStdout(t, func() int {
		return Run([]string{"--config-locations", cfgPath})
	})
	if code != 0 || !strings.Contains(out, "godl") {
		t.Fatalf("expected --config-locations to run --version, got code=%d out=%q", code, out)
	}
}

func TestCLIDirectURLSimulateWithSortAndMatchFilter(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("fake-mp4-data"))
	}))
	defer ts.Close()

	code, _ := captureStdout(t, func() int {
		return Run([]string{
			"--ignore-config",
			"-s", "-q",
			"-S", "res:1080,codec:h264",
			"--match-filter", "!is_live",
			"--compat-options", "youtube-dl,-filename",
			ts.URL + "/sample_clip.mp4",
		})
	})
	if code != 0 {
		t.Fatalf("expected simulate run to succeed with exit 0, got %d", code)
	}
}

func TestCLIFlagsHelpersIntegration(t *testing.T) {
	// Проверка связки selector.PickSorted + utils.CompileMatchFilter + options + cookies
	info := &model.VideoInfo{
		ID:        "vid42",
		Title:     "Integration Clip",
		Extractor: "youtube",
		Duration:  180,
		ViewCount: 5000,
		Formats: []model.Format{
			{ID: "248", Ext: "webm", Height: 1080, VCodec: "vp9", HasVideo: true, Quality: 200},
			{ID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1.640028", HasVideo: true, Quality: 150},
			{ID: "140", Ext: "m4a", ACodec: "mp4a.40.2", HasAudio: true, ABR: 128, Quality: 100},
		},
	}

	mf, err := utils.CompileMatchFilter("duration <= 300 & view_count >= 1000 & !is_live")
	if err != nil {
		t.Fatal(err)
	}
	if ok, reason := mf.Match(info); !ok {
		t.Fatalf("expected filter match, got %s", reason)
	}

	sel, err := selector.PickSorted(info, "bv+ba", "codec:h264,ext:mp4:m4a")
	if err != nil || sel.Video == nil || sel.Video.ID != "137" {
		t.Fatalf("expected PickSorted to pick 137, got sel=%+v err=%v", sel, err)
	}

	co := cfgopts.ParseCompatOptions("youtube-dl,-filename")
	if !co.Has("list-formats") || co.Has("filename") {
		t.Fatalf("unexpected compat options: %v", co.List())
	}

	pps, err := cfgopts.ParseUsePostprocessor("XAttrMetadata,Exec:cmd=echo ok")
	if err != nil || len(pps) != 2 {
		t.Fatalf("unexpected postprocessors: %+v err=%v", pps, err)
	}

	bs, err := cookies.ParseBrowserSpec("chrome:Default")
	if err != nil || bs.Browser != "chrome" || bs.Profile != "Default" {
		t.Fatalf("unexpected browser spec: %+v err=%v", bs, err)
	}
}
