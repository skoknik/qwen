// Package lefigaro — экстрактор Le Figaro lefigaro.fr (1-to-1 аналог yt_dlp/extractor/lefigaro.py).
package lefigaro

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

func (e *Extractor) Name() string { return "lefigaro" }

func (e *Extractor) Domains() []string {
	return []string{"lefigaro.fr", "www.lefigaro.fr", "video.lefigaro.fr"}
}

var reFigaroPath = regexp.MustCompile(`/figaro/video/[^/?#]+-(\d+)|-(\d{8})$`)
var reFigaroDM = regexp.MustCompile(`dailymotion\.com/(?:embed/)?video/([a-z0-9]+)|data-video-id=["']([a-zA-Z0-9_-]+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFigaroPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Le Figaro: %w", err)
	}
	m := reFigaroDM.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("ID видео Le Figaro не найден на %s", u)
	}
	vid := string(m[1])
	if vid == "" {
		vid = string(m[2])
	}
	apiURL := "https://www.lefigaro.fr/api/video/" + vid
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Le Figaro API: %w", err)
	}
	return ParseVideoJSON(raw, vid, u.String())
}

type figaroResp struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	HLSURL   string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео Le Figaro.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp figaroResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Le Figaro: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток Le Figaro %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Poster,
		Uploader:   "Le Figaro",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lefigaro",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
