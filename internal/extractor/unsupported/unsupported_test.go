package unsupported

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestUnsupportedExtractorsMatchAndError(t *testing.T) {
	drm := &KnownDRMIE{}
	u1, _ := url.Parse("https://www.disneyplus.com/movies/example")
	if !drm.Match(u1) {
		t.Fatalf("expected KnownDRMIE to match disneyplus.com")
	}
	if _, err := drm.Extract(context.Background(), u1, nil); err == nil || !strings.Contains(err.Error(), "DRM protection") {
		t.Fatalf("expected DRM error, got %v", err)
	}

	uPodcast, _ := url.Parse("https://plus.rtl.de/podcast/show-123")
	if drm.Match(uPodcast) {
		t.Fatalf("expected plus.rtl.de/podcast/ to be excluded from KnownDRMIE")
	}

	piracy := &KnownPiracyIE{}
	u2, _ := url.Parse("https://gofile.io/d/abc")
	if !piracy.Match(u2) {
		t.Fatalf("expected KnownPiracyIE to match gofile.io")
	}
	if _, err := piracy.Extract(context.Background(), u2, nil); err == nil || !strings.Contains(err.Error(), "piracy") {
		t.Fatalf("expected piracy error, got %v", err)
	}

	liab := &KnownLiabilityIE{}
	u3, _ := url.Parse("https://suno.com/song/123")
	if !liab.Match(u3) {
		t.Fatalf("expected KnownLiabilityIE to match suno.com")
	}
	if _, err := liab.Extract(context.Background(), u3, nil); err == nil || !strings.Contains(err.Error(), "will not be supported") {
		t.Fatalf("expected liability error, got %v", err)
	}
}
