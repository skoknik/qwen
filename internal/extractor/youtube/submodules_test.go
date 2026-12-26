package youtube

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestYoutubeMistakesAndRedirects(t *testing.T) {
	truncURL := &YoutubeTruncatedURLIE{}
	u1, _ := url.Parse("https://www.youtube.com/watch?feature=foo")
	if !truncURL.Match(u1) {
		t.Fatalf("expected YoutubeTruncatedURLIE to match %s", u1)
	}
	if _, err := truncURL.Extract(context.Background(), u1, nil); err == nil || !strings.Contains(err.Error(), "quote the URL") {
		t.Fatalf("unexpected error: %v", err)
	}

	truncID := &YoutubeTruncatedIDIE{}
	u2, _ := url.Parse("https://www.youtube.com/watch?v=N_708QY7Ob")
	if !truncID.Match(u2) {
		t.Fatalf("expected YoutubeTruncatedIDIE to match %s", u2)
	}
	if _, err := truncID.Extract(context.Background(), u2, nil); err == nil || !strings.Contains(err.Error(), "Incomplete YouTube ID") {
		t.Fatalf("unexpected error: %v", err)
	}

	notif := &YoutubeNotificationsIE{}
	if !notif.MatchRaw(":ytnotif") {
		t.Fatalf("expected :ytnotif to match YoutubeNotificationsIE")
	}

	if got, ok := (&YoutubeYtBeIE{}).ResolveURL("https://youtu.be/dQw4w9WgXcQ"); !ok || got != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Fatalf("YoutubeYtBeIE unexpected: %q %v", got, ok)
	}
	if got, ok := (&YoutubeYtUserIE{}).ResolveURL("ytuser:GoogleDevelopers"); !ok || got != "https://www.youtube.com/user/GoogleDevelopers" {
		t.Fatalf("YoutubeYtUserIE unexpected: %q %v", got, ok)
	}
	if got, ok := YoutubeWatchLaterIE.ResolveURL(":ytwatchlater"); !ok || !strings.Contains(got, "list=WL") {
		t.Fatalf("YoutubeWatchLaterIE unexpected: %q %v", got, ok)
	}
	if got, ok := (&YoutubeConsentRedirectIE{}).ResolveURL("https://consent.youtube.com/m?continue=https%3A%2F%2Fwww.youtube.com%2Fwatch%3Fv%3DdQw4w9WgXcQ"); !ok || !strings.Contains(got, "dQw4w9WgXcQ") {
		t.Fatalf("YoutubeConsentRedirectIE unexpected: %q %v", got, ok)
	}
}
