// Package azmedien — экстрактор AZ Medien telezueri.ch / telebaern.tv (1-to-1 аналог yt_dlp/extractor/azmedien.py).
package azmedien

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

func (e *Extractor) Name() string { return "azmedien" }

func (e *Extractor) Domains() []string {
	return []string{"telezueri.ch", "www.telezueri.ch", "telebaern.tv", "telem1.ch", "tv24.ch"}
}

var reAZID = regexp.MustCompile(`-(\d{6,})(?:$|[/?#])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAZID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "azmedien"
	if m := reAZID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.telezueri.ch/api/v1/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AZMedien API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type azVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"lead"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"poster"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео AZ Medien.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v azVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON AZMedien: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток AZMedien %s не найден", id)
	}
	if v.ID != "" {
		id = v.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "azmedien",
		Formats: []model.Format{{
			ID:       "azmedien-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
