// Package washingtonpost — экстрактор The Washington Post (1-to-1 аналог yt_dlp/extractor/washingtonpost.py).
package washingtonpost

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

func (e *Extractor) Name() string { return "washingtonpost" }

func (e *Extractor) Domains() []string {
	return []string{"washingtonpost.com", "www.washingtonpost.com"}
}

var reWaPoUUID = regexp.MustCompile(`/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWaPoUUID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWaPoUUID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь UUID Washington Post из %s", u)
	}
	uuid := m[1]
	apiURL := "https://www.washingtonpost.com/video-api/v1/ansvideos/findByUuid?uuid=" + uuid
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Washington Post API: %w", err)
	}
	return ParseVideoJSON(raw, uuid, u.String())
}

type wapoVideo struct {
	ID          string `json:"_id"`
	Headlines   struct {
		Basic string `json:"basic"`
	} `json:"headlines"`
	Description struct {
		Basic string `json:"basic"`
	} `json:"description"`
	DurationMS float64 `json:"duration"`
	Streams    []struct {
		URL        string `json:"url"`
		StreamType string `json:"stream_type"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает ANS JSON видео The Washington Post.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var list []wapoVideo
	if err := json.Unmarshal(data, &list); err != nil {
		var single wapoVideo
		if err2 := json.Unmarshal(data, &single); err2 != nil {
			return nil, fmt.Errorf("разбор JSON Washington Post: %w", err)
		}
		list = []wapoVideo{single}
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("видео Washington Post %s не найдено", fallbackID)
	}
	v := list[0]
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Headlines.Basic,
		Description: v.Description.Basic,
		Duration:    v.DurationMS / 1000.0,
		Uploader:    "The Washington Post",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "washingtonpost",
	}
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if s.StreamType == "ts" || s.StreamType == "hls" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("wapo-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Washington Post %s не найдены", id)
	}
	return info, nil
}
