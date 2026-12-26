// Package ivoox — экстрактор iVoox ivoox.com (1-to-1 аналог yt_dlp/extractor/ivoox.py).
package ivoox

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

func (e *Extractor) Name() string { return "ivoox" }

func (e *Extractor) Domains() []string {
	return []string{"ivoox.com", "www.ivoox.com", "m.ivoox.com"}
}

var reIVooxID = regexp.MustCompile(`-audios-mp3_rf_(\d+)_1\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIVooxID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIVooxID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID iVoox из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("iVoox page: %w", err)
	}
	return ParseEpisodeHTML(htmlDoc, id, u.String()), nil
}

// ParseEpisodeHTML извлекает метаданные и ссылку на MP3 эпизода iVoox.
func ParseEpisodeHTML(htmlDoc, id, pageURL string) *model.VideoInfo {
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "iVoox " + id
	}
	mp3URL := fmt.Sprintf("https://www.ivoox.com/listen_mn_%s_1.mp3", id)
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "iVoox",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ivoox",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      mp3URL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}
}
