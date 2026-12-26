// Package vidyard — экстрактор Vidyard play.vidyard.com / share.vidyard.com (1-to-1 аналог yt_dlp/extractor/vidyard.py).
package vidyard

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

func (e *Extractor) Name() string { return "vidyard" }

func (e *Extractor) Domains() []string {
	return []string{"play.vidyard.com", "share.vidyard.com", "vidyard.com"}
}

var reVidyardUUID = regexp.MustCompile(`/(?:watch/)?([A-Za-z0-9_-]{16,32})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVidyardUUID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVidyardUUID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь UUID Vidyard из %s", u)
	}
	id := m[1]
	apiURL := "https://play.vidyard.com/player/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Vidyard API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type vidyardPlayer struct {
	Payload struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Chapters    []struct {
			Name     string `json:"name"`
			Duration int    `json:"length_in_seconds"`
			Sources  struct {
				HLS []struct {
					URL     string `json:"url"`
					Profile string `json:"profile"`
				} `json:"hls"`
				MP4 []struct {
					URL     string `json:"url"`
					Profile string `json:"profile"`
				} `json:"mp4"`
			} `json:"sources"`
		} `json:"chapters"`
	} `json:"payload"`
}

// ParsePlayerJSON разбирает JSON play.vidyard.com/player/<uuid>.json.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var vp vidyardPlayer
	if err := json.Unmarshal(data, &vp); err != nil {
		return nil, fmt.Errorf("разбор JSON Vidyard: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       vp.Payload.Name,
		Description: vp.Payload.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vidyard",
	}
	if len(vp.Payload.Chapters) > 0 {
		ch := vp.Payload.Chapters[0]
		if info.Title == "" {
			info.Title = ch.Name
		}
		info.Duration = ch.Duration
		for i, h := range ch.Sources.HLS {
			if h.URL == "" {
				continue
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("vidyard-hls-%d", i),
				URL:      h.URL,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		for i, m := range ch.Sources.MP4 {
			if m.URL == "" {
				continue
			}
			height := 720
			fmt.Sscanf(m.Profile, "%dp", &height)
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("vidyard-mp4-%d", i),
				URL:      m.URL,
				Ext:      "mp4",
				Protocol: "https",
				Height:   height,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + height,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Vidyard %s не найдены", id)
	}
	return info, nil
}
