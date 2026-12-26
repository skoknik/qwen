// Package americastestkitchen — экстрактор America's Test Kitchen americastestkitchen.com (1-to-1 аналог yt_dlp/extractor/americastestkitchen.py).
package americastestkitchen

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

func (e *Extractor) Name() string { return "americastestkitchen" }

func (e *Extractor) Domains() []string {
	return []string{"americastestkitchen.com", "www.americastestkitchen.com", "cookscountry.com"}
}

var reATKPath = regexp.MustCompile(`/(?:episode|videos)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reATKPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "atk"
	if m := reATKPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.americastestkitchen.com/api/v6/videos/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ATK API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type atkVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"photoUrl"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON эпизода America's Test Kitchen.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v atkVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON ATK: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток ATK %s не найден", id)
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
		Extractor:   "americastestkitchen",
		Formats: []model.Format{{
			ID:       "atk-hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
