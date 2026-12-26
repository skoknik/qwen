// Package popcorntv — экстрактор PopcornTV (Италия) popcorntv.it (1-to-1 аналог yt_dlp/extractor/popcorntv.py).
package popcorntv

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "popcorntv" }

func (e *Extractor) Domains() []string {
	return []string{"popcorntv.it", "www.popcorntv.it", "cinema.popcorntv.it", "anime.popcorntv.it"}
}

var (
	rePopcornID    = regexp.MustCompile(`/guarda/[^/]+/(\d+)`)
	rePopcornTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	rePopcornThumb = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	rePopcornHLS   = regexp.MustCompile(`contentUrl"\s*:\s*"(https?://[^"]+\.m3u8[^"]*)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePopcornID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePopcornID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID PopcornTV из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("PopcornTV HTML: %w", err)
	}
	return ParsePageHTML(string(raw), m[1], u.String())
}

// ParsePageHTML извлекает HLS-поток и метаданные со страницы PopcornTV.
func ParsePageHTML(html, videoID, pageURL string) (*model.VideoInfo, error) {
	title := "PopcornTV " + videoID
	if m := rePopcornTitle.FindStringSubmatch(html); m != nil {
		title = m[1]
	}
	var thumb string
	if m := rePopcornThumb.FindStringSubmatch(html); m != nil {
		thumb = m[1]
	}
	info := &model.VideoInfo{
		ID:         videoID,
		Title:      title,
		Thumbnail:  thumb,
		Uploader:   "PopcornTV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "popcorntv",
	}
	if m := rePopcornHLS.FindStringSubmatch(html); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: m[1], ManifestURL: m[1],
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки PopcornTV %s не найдены", videoID)
	}
	return info, nil
}
