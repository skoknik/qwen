// 1-to-1 реализация yt_dlp/extractor/youtube/_mistakes.py:
// YoutubeTruncatedURLIE и YoutubeTruncatedIDIE.
package youtube

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

var (
	reYoutubeTruncatedURL = regexp.MustCompile(`(?i)^(?:https?://)?(?:\w+\.)?youtube(?:-nocookie)?\.com/(?:watch\?(?:feature=[a-z_]+|annotation_id=annotation_[^&]+|x-yt-cl=[0-9]+|hl=[^&]*|t=[0-9]+)?|attribution_link\?a=[^&]+)$`)
	reYoutubeTruncatedID  = regexp.MustCompile(`^https?://(?:www\.)?youtube\.com/watch\?v=([0-9A-Za-z_-]{1,10})$`)
)

// YoutubeTruncatedURLIE — 1-to-1 аналог YoutubeTruncatedURLIE из yt_dlp/extractor/youtube/_mistakes.py.
type YoutubeTruncatedURLIE struct{}

func (*YoutubeTruncatedURLIE) Name() string { return "youtube:truncated_url" }
func (*YoutubeTruncatedURLIE) Match(u *url.URL) bool {
	return u != nil && reYoutubeTruncatedURL.MatchString(u.String())
}
func (*YoutubeTruncatedURLIE) Extract(_ context.Context, _ *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	return nil, fmt.Errorf(`Did you forget to quote the URL? Remember that & is a meta character in most shells, so you want to put the URL in quotes, like godl "https://www.youtube.com/watch?feature=foo&v=YE7VzlLtp-4" or simply godl YE7VzlLtp-4 .`)
}

// YoutubeTruncatedIDIE — 1-to-1 аналог YoutubeTruncatedIDIE из yt_dlp/extractor/youtube/_mistakes.py.
type YoutubeTruncatedIDIE struct{}

func (*YoutubeTruncatedIDIE) Name() string { return "youtube:truncated_id" }
func (*YoutubeTruncatedIDIE) Match(u *url.URL) bool {
	return u != nil && reYoutubeTruncatedID.MatchString(u.String())
}
func (*YoutubeTruncatedIDIE) Extract(_ context.Context, u *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	m := reYoutubeTruncatedID.FindStringSubmatch(u.String())
	vid := ""
	if len(m) >= 2 {
		vid = m[1]
	}
	return nil, fmt.Errorf("Incomplete YouTube ID %s. URL %s looks truncated.", vid, u.String())
}
