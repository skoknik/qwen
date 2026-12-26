// Package gazeta — экстрактор Gazeta.ru (Россия) gazeta.ru (1-to-1 аналог yt_dlp/extractor/gazeta.py).
package gazeta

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

func (e *Extractor) Name() string { return "gazeta" }

func (e *Extractor) Domains() []string {
	return []string{"gazeta.ru", "www.gazeta.ru", "m.gazeta.ru"}
}

var (
	reGazetaPath  = regexp.MustCompile(`/(?:video|news|social|politics)/[^/]+`)
	reGazetaEmbed = regexp.MustCompile(`data-video-id="(\d+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGazetaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Gazeta.ru HTML: %w", err)
	}
	m := reGazetaEmbed.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("ID видео Gazeta.ru не найден на %s", u)
	}
	apiURL := "https://vp.rambler.ru/api/v2/media/" + string(m[1]) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Gazeta.ru Media API: %w", err)
	}
	return ParseMediaJSON(raw, string(m[1]), u.String())
}

type gazetaMedia struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Preview  string  `json:"preview"`
	HLSURL   string  `json:"hls_url"`
	MP4URL   string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON видео Gazeta.ru.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m gazetaMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Gazeta.ru: %w", err)
	}
	id := fallbackID
	if m.ID > 0 {
		id = fmt.Sprintf("%d", m.ID)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      m.Title,
		Duration:   m.Duration,
		Thumbnail:  m.Preview,
		Uploader:   "Gazeta.ru",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gazeta",
	}
	if m.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: m.HLSURL, ManifestURL: m.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if m.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: m.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Gazeta.ru %s не найдены", id)
	}
	return info, nil
}
