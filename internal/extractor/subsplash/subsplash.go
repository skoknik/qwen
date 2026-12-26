// Package subsplash — экстрактор Subsplash subsplash.com (1-to-1 аналог yt_dlp/extractor/subsplash.py).
package subsplash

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

func (e *Extractor) Name() string { return "subsplash" }

func (e *Extractor) Domains() []string {
	return []string{"subsplash.com", "www.subsplash.com", "subspla.sh"}
}

var reSubsplashID = regexp.MustCompile(`/(?:media/mi/|li/)\+?([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSubsplashID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSubsplashID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Subsplash из %s", u)
	}
	apiURL := "https://core.subsplash.com/media/v1/media-items/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Subsplash API: %w", err)
	}
	return ParseMediaItemJSON(raw, m[1], u.String())
}

type subsplashItem struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Summary    string  `json:"summary_text"`
	Duration   float64 `json:"duration"`
	Thumbnail  string  `json:"thumbnail_url"`
	HLSURL     string  `json:"hls_url"`
	AudioURL   string  `json:"audio_url"`
}

// ParseMediaItemJSON разбирает JSON элемента Subsplash API.
func ParseMediaItemJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var item subsplashItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("разбор JSON Subsplash: %w", err)
	}
	id := item.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       item.Title,
		Description: item.Summary,
		Duration:    item.Duration,
		Thumbnail:   item.Thumbnail,
		Uploader:    "Subsplash",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "subsplash",
	}
	if item.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: item.HLSURL, ManifestURL: item.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if item.AudioURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "audio", URL: item.AudioURL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 256,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Subsplash %s не найдены", id)
	}
	return info, nil
}
