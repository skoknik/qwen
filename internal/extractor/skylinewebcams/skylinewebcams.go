// Package skylinewebcams — экстрактор SkylineWebcams skylinewebcams.com (1-to-1 аналог yt_dlp/extractor/skylinewebcams.py).
package skylinewebcams

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "skylinewebcams" }

func (e *Extractor) Domains() []string {
	return []string{"skylinewebcams.com", "www.skylinewebcams.com"}
}

var reSkylineCam = regexp.MustCompile(`/webcam/[^/?#]+/[^/?#]+/[^/?#]+/([^/?#.]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSkylineCam.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "skylinewebcams"
	if m := reSkylineCam.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.skylinewebcams.com/api/cam/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SkylineWebcams: %w", err)
	}
	return ParseCamJSON(raw, id, u.String())
}

type skylineCam struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Thumbnail   string `json:"thumbnail"`
	Source      string `json:"source"`
}

// ParseCamJSON разбирает JSON-данные веб-камеры SkylineWebcams.
func ParseCamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c skylineCam
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON SkylineWebcams: %w", err)
	}
	if c.Source == "" {
		return nil, fmt.Errorf("поток SkylineWebcams %s не найден", id)
	}
	title := c.Title
	if title == "" {
		title = "SkylineWebcams " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: c.Description,
		Thumbnail:   c.Thumbnail,
		IsLive:      true,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "skylinewebcams",
		Formats: []model.Format{{
			ID:       "skyline-hls",
			URL:      c.Source,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: false,
			Quality:  11080,
		}},
	}, nil
}
