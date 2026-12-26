// Package bet — экстрактор BET bet.com (1-to-1 аналог yt_dlp/extractor/bet.py).
package bet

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

func (e *Extractor) Name() string { return "bet" }

func (e *Extractor) Domains() []string {
	return []string{"bet.com", "www.bet.com"}
}

var reBETID = regexp.MustCompile(`/(?:video-clips|episodes)/([a-z0-9]{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBETID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBETID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BET из %s", u)
	}
	id := m[1]
	apiURL := "https://www.bet.com/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BET API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type betVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON видео BET.com.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v betVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON BET: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("поток BET %s не найден", fallbackID)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		Uploader:    "BET",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bet",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      v.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
