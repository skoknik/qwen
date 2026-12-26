// Package rozhlas — экстрактор Cesky rozhlas / mujRozhlas (Чехия) rozhlas.cz (1-to-1 аналог yt_dlp/extractor/rozhlas.py).
package rozhlas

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

func (e *Extractor) Name() string { return "rozhlas" }

func (e *Extractor) Domains() []string {
	return []string{"rozhlas.cz", "www.rozhlas.cz", "mujrozhlas.cz", "www.mujrozhlas.cz", "radiozurnal.rozhlas.cz"}
}

var reRozhlasID = regexp.MustCompile(`(?:-(\d+)|/episode/([a-zA-Z0-9-]+))`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRozhlasID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRozhlasID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Rozhlas из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://api.mujrozhlas.cz/episodes/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Rozhlas API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type rozhlasResp struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Asset       struct {
				URL string `json:"url"`
			} `json:"asset"`
			AudioLinks []struct {
				URL      string  `json:"url"`
				Variant  string  `json:"variant"`
				Bitrate  int     `json:"bitrate"`
				Duration float64 `json:"duration"`
			} `json:"audioLinks"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParseEpisodeJSON разбирает JSON api.mujrozhlas.cz.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rozhlasResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Rozhlas: %w", err)
	}
	attr := resp.Data.Attributes
	id := resp.Data.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       attr.Title,
		Description: attr.Description,
		Thumbnail:   attr.Asset.URL,
		Uploader:    "Cesky rozhlas",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rozhlas",
	}
	for i, al := range attr.AudioLinks {
		if al.URL == "" {
			continue
		}
		if info.Duration == 0 && al.Duration > 0 {
			info.Duration = al.Duration
		}
		ext := al.Variant
		if ext == "" {
			ext = "mp3"
		}
		proto := "https"
		manifest := ""
		if ext == "hls" {
			proto = "m3u8"
			manifest = al.URL
			ext = "m4a"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("audio-%d", i), URL: al.URL, ManifestURL: manifest,
			Ext: ext, Protocol: proto, HasVideo: false, HasAudio: true, Quality: al.Bitrate,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Rozhlas %s не найдены", id)
	}
	return info, nil
}
