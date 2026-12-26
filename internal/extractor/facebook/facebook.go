// Package facebook — экстрактор Facebook Video/Reels (1-to-1 аналог yt_dlp/extractor/facebook.py).
package facebook

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "facebook" }

func (e *Extractor) Domains() []string {
	return []string{"facebook.com", "fb.watch", "m.facebook.com", "web.facebook.com"}
}

var (
	reFBID    = regexp.MustCompile(`(?:/videos/|/reel/|/watch/?\?v=)(\d+)`)
	reHD      = regexp.MustCompile(`"(?:browser_native_hd_url|playable_url_quality_hd|hd_src)"\s*:\s*"([^"]+)"`)
	reSD      = regexp.MustCompile(`"(?:browser_native_sd_url|playable_url|sd_src)"\s*:\s*"([^"]+)"`)
	reFBTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	if strings.Contains(u.Host, "fb.watch") {
		return len(strings.Trim(u.Path, "/")) > 0
	}
	return reFBID.MatchString(u.String()) || strings.Contains(u.Path, "/watch") || strings.Contains(u.Path, "/reel/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), map[string]string{
		"Accept": "text/html,application/xhtml+xml",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Facebook: %w", err)
	}
	id := ""
	if m := reFBID.FindStringSubmatch(u.String()); m != nil {
		id = m[1]
	} else {
		id = strings.Trim(u.Path, "/")
	}
	return ParseHTML(string(raw), id, u.String())
}

// ParseHTML извлекает SD и HD потоки со страницы Facebook.
func ParseHTML(body, id, pageURL string) (*model.VideoInfo, error) {
	title := "Facebook Video " + id
	if m := reFBTitle.FindStringSubmatch(body); m != nil {
		title = html.UnescapeString(strings.TrimSpace(m[1]))
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "facebook",
	}

	if m := reHD.FindStringSubmatch(body); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hd",
			URL:      unescapeJSURL(m[1]),
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "HD",
		})
	}
	if m := reSD.FindStringSubmatch(body); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "sd",
			URL:      unescapeJSURL(m[1]),
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   360,
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
			Label:    "SD",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Facebook не найдены для %s", id)
	}
	return info, nil
}

func unescapeJSURL(s string) string {
	s = strings.ReplaceAll(s, `\/`, `/`)
	s = strings.ReplaceAll(s, `\u0025`, `%`)
	s = strings.ReplaceAll(s, `\u0026`, `&`)
	return s
}
