// Package gotostage — экстрактор GoToStage gotostage.com (1-to-1 аналог yt_dlp/extractor/gotostage.py).
package gotostage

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

func (e *Extractor) Name() string { return "gotostage" }

func (e *Extractor) Domains() []string {
	return []string{"gotostage.com", "www.gotostage.com"}
}

var reGoToStageID = regexp.MustCompile(`/channel/[^/]+/recording/([0-9a-f]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGoToStageID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGoToStageID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GoToStage из %s", u)
	}
	apiURL := "https://api.gotostage.com/p/v1/assets/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GoToStage API: %w", err)
	}
	return ParseAssetJSON(raw, m[1], u.String())
}

type gtsAsset struct {
	AssetKey    string  `json:"assetKey"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnailUrl"`
	Formats     []struct {
		FormatType string `json:"formatType"`
		URL        string `json:"url"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
	} `json:"formats"`
}

// ParseAssetJSON разбирает JSON ассета GoToStage API.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a gtsAsset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON GoToStage: %w", err)
	}
	id := a.AssetKey
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		Uploader:    "GoToStage",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gotostage",
	}
	for i, f := range a.Formats {
		if f.URL == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if f.FormatType == "hls" {
			proto = "m3u8"
			manifest = f.URL
		}
		q := f.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("fmt-%d", i), URL: f.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Width: f.Width, Height: f.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GoToStage %s не найдены", id)
	}
	return info, nil
}
