// Package playsuisse — экстрактор Play Suisse playsuisse.ch (1-to-1 аналог yt_dlp/extractor/playsuisse.py).
package playsuisse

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

func (e *Extractor) Name() string { return "playsuisse" }

func (e *Extractor) Domains() []string {
	return []string{"playsuisse.ch", "www.playsuisse.ch"}
}

var rePSID = regexp.MustCompile(`/(?:watch|detail)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Play Suisse из %s", u)
	}
	apiURL := "https://www.playsuisse.ch/api/v1/assets/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Play Suisse API: %w", err)
	}
	return ParseAssetJSON(raw, m[1], u.String())
}

type psAsset struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Medias      []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"medias"`
}

// ParseAssetJSON разбирает JSON Play Suisse GraphQL/REST API.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a psAsset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Play Suisse: %w", err)
	}
	id := a.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Name,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		Uploader:    "Play Suisse",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "playsuisse",
	}
	for i, md := range a.Medias {
		if md.URL == "" {
			continue
		}
		proto := "m3u8"
		if md.Type == "DASH" {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("ps-%d", i), URL: md.URL, ManifestURL: md.URL,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Play Suisse %s не найдены", id)
	}
	return info, nil
}
