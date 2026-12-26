package postprocess

import (
	"strings"
	"testing"
)

func TestExecPPExpandCommand(t *testing.T) {
	pp := NewExecPP("echo {}")
	got := pp.ExpandCommand("/tmp/my video.mp4")
	if !strings.Contains(got, "/tmp/my video.mp4") || !strings.HasPrefix(got, "echo ") {
		t.Fatalf("ExpandCommand({}) = %q", got)
	}

	pp2 := NewExecPP("ls -la")
	got2 := pp2.ExpandCommand("clip.mp4")
	if !strings.HasPrefix(got2, "ls -la ") || !strings.Contains(got2, "clip.mp4") {
		t.Fatalf("ExpandCommand(append) = %q", got2)
	}
}
