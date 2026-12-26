// Package thisamericanlife — экстрактор подкаста This American Life thisamericanlife.org (1-to-1 аналог yt_dlp/extractor/thisamericanlife.py).
package thisamericanlife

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

func (e *Extractor) Name() string { return "thisamericanlife" }

func (e *Extractor) Domains() []string {
	return []string{"thisamericanlife.org", "www.thisamericanlife.org"}
}

var reTALID = regexp.MustCompile(`^/(\d+)(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTALID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTALID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь номер эпизода This American Life из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("This American Life HTML: %w", err)
	}
	return ParseEpisodeHTML(body, m[1], u.String())
}

var (
	reTALTitle = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reTALDesc  = regexp.MustCompile(`<meta[^>]+property="og:description"[^>]+content="([^"]+)"`)
	reTALAudio = regexp.MustCompile(`https?://[^"'\s]+\.mp3(?:\?[^"'\s]*)?`)
)

// ParseEpisodeHTML извлекает метаданные и MP3-поток эпизода This American Life.
func ParseEpisodeHTML(html []byte, id, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:         id,
		Uploader:   "This American Life",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "thisamericanlife",
	}
	if m := reTALTitle.FindSubmatch(html); m != nil {
		info.Title = string(m[1])
	}
	if m := reTALDesc.FindSubmatch(html); m != nil {
		info.Description = string(m[1])
	}
	audioURL := fmt.Sprintf("https://stream.thisamericanlife.org/%s/%s.mp3", id, id)
	if m := reTALAudio.Find(html); m != nil {
		audioURL = string(m)
	}
	info.Formats = []model.Format{{
		ID: "mp3", URL: audioURL,
		Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 128,
	}}
	return info, nil
}
