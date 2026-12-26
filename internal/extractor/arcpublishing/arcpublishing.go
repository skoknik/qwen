// Package arcpublishing — экстрактор Arc Publishing Video (Arc XP) arcpublishing.com (1-to-1 аналог yt_dlp/extractor/arcpublishing.py).
package arcpublishing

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

func (e *Extractor) Name() string { return "arcpublishing" }

func (e *Extractor) Domains() []string {
	return []string{"arcpublishing.com", "goldfish.arcpublishing.com"}
}

var reArcUUID = regexp.MustCompile(`([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reArcUUID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reArcUUID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь UUID Arc Publishing из %s", u)
	}
	apiURL := "https://www.washingtonpost.com/pb/api/v2/render/feature/video/playlist?uuid=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Arc Publishing API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type arcVideo struct {
	ID         string `json:"_id"`
	DurationMS float64 `json:"duration"`
	Headlines  struct {
		Basic string `json:"basic"`
	} `json:"headlines"`
	Description struct {
		Basic string `json:"basic"`
	} `json:"description"`
	PromoImage struct {
		URL string `json:"url"`
	} `json:"promo_image"`
	Streams []struct {
		StreamType string `json:"stream_type"`
		URL        string `json:"url"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON видео Arc Publishing (ANS format).
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v arcVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Arc Publishing: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Headlines.Basic,
		Description: v.Description.Basic,
		Duration:    v.DurationMS / 1000.0,
		Thumbnail:   v.PromoImage.URL,
		Uploader:    "Arc Publishing",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "arcpublishing",
	}
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if s.StreamType == "ts" || s.StreamType == "hls" {
			proto = "m3u8"
			manifest = s.URL
		}
		q := s.Height * 10
		if q == 0 {
			q = 10800
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("arc-%d", i), URL: s.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Width: s.Width, Height: s.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Arc Publishing %s не найдены", id)
	}
	return info, nil
}
