// Package premiershiprugby — экстрактор Premiership Rugby premiershiprugby.com (1-to-1 аналог yt_dlp/extractor/premiershiprugby.py).
package premiershiprugby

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

func (e *Extractor) Name() string { return "premiershiprugby" }

func (e *Extractor) Domains() []string {
	return []string{"premiershiprugby.com", "www.premiershiprugby.com"}
}

var rePRPath = regexp.MustCompile(`/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePRPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "premiershiprugby"
	if m := rePRPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.premiershiprugby.com/api/video/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PremiershipRugby: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type prVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные матча Premiership Rugby.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v prVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON PremiershipRugby: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток PremiershipRugby %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "Premiership Rugby " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "premiershiprugby",
		Formats: []model.Format{{
			ID:       "pr-hls",
			URL:      v.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
