// Package dailymotion — экстрактор Dailymotion (аналог yt_dlp/extractor/dailymotion.py).
package dailymotion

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

func (e *Extractor) Name() string      { return "dailymotion" }
func (e *Extractor) Domains() []string { return []string{"dailymotion.com", "dai.ly"} }

var reID = regexp.MustCompile(`(?:dailymotion\.com/(?:video|embed/video)/|dai\.ly/)([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reID.MatchString(u.String())
}

type metadataResp struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Owner    struct {
		Screenname string `json:"screenname"`
	} `json:"owner"`
	Posters   map[string]string `json:"posters"`
	Qualities map[string][]struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"qualities"`
	Error *struct {
		Title   string `json:"title"`
		Message string `json:"message"`
	} `json:"error"`
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Dailymotion из %s", u)
	}
	id := m[1]
	metaURL := "https://www.dailymotion.com/player/metadata/video/" + id
	raw, err := opts.Client.GetContext(ctx, metaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("запрос Dailymotion metadata: %w", err)
	}
	return ParseMetadata(raw, id)
}

// ParseMetadata разбирает JSON ответа /player/metadata/video/<id>.
func ParseMetadata(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var resp metadataResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Dailymotion: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("dailymotion: %s (%s)", resp.Error.Title, resp.Error.Message)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		URL:        "https://www.dailymotion.com/video/" + id,
		WebpageURL: "https://www.dailymotion.com/video/" + id,
		Extractor:  "dailymotion",
		Duration:   resp.Duration,
		Uploader:   resp.Owner.Screenname,
		Thumbnail:  resp.Posters["720"],
	}

	for q, list := range resp.Qualities {
		for idx, item := range list {
			if item.URL == "" {
				continue
			}
			proto := "https"
			ext := "mp4"
			if item.Type == "application/x-mpegURL" {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:          fmt.Sprintf("%s-%d", q, idx),
				URL:         item.URL,
				ManifestURL: item.URL,
				Ext:         ext,
				Protocol:    proto,
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10500,
				Label:       "dailymotion " + q + " (" + proto + ")",
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы Dailymotion не найдены")
	}
	return info, nil
}
