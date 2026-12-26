// Package yahoo — экстрактор Yahoo Video / News / Sports yahoo.com (1-to-1 аналог yt_dlp/extractor/yahoo.py).
package yahoo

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

func (e *Extractor) Name() string { return "yahoo" }

func (e *Extractor) Domains() []string {
	return []string{"yahoo.com", "www.yahoo.com", "news.yahoo.com", "finance.yahoo.com", "sports.yahoo.com"}
}

var reYahooSlug = regexp.MustCompile(`/video/([^/?#]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYahooSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYahooSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Yahoo из %s", u)
	}
	id := m[1]
	apiURL := "https://video-api.yql.yahoo.com/v1/video/sapi/streams/" + url.PathEscape(id) + "?format=m3u8,mp4"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Yahoo Video API: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type yahooResp struct {
	Query struct {
		Results struct {
			MediaObj []struct {
				Meta struct {
					ID          string  `json:"id"`
					Title       string  `json:"title"`
					Description string  `json:"description"`
					Duration    float64 `json:"duration"`
					Thumbnail   string  `json:"thumbnail"`
				} `json:"meta"`
				StreamingURL string `json:"streaming_url"`
				Streams      []struct {
					Host   string `json:"host"`
					Path   string `json:"path"`
					Height int    `json:"height"`
				} `json:"streams"`
			} `json:"mediaObj"`
		} `json:"results"`
	} `json:"query"`
}

// ParseStreamJSON разбирает JSON SAPI Yahoo Video.
func ParseStreamJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp yahooResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Yahoo: %w", err)
	}
	objs := resp.Query.Results.MediaObj
	if len(objs) == 0 {
		return nil, fmt.Errorf("видео Yahoo %s не найдено", fallbackID)
	}
	m := objs[0]
	id := m.Meta.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Meta.Title,
		Description: m.Meta.Description,
		Duration:    m.Meta.Duration,
		Thumbnail:   m.Meta.Thumbnail,
		Uploader:    "Yahoo",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "yahoo",
	}
	if m.StreamingURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      m.StreamingURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, s := range m.Streams {
		if s.Host == "" || s.Path == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      s.Host + s.Path,
			Ext:      "mp4",
			Protocol: "https",
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Yahoo %s не найдены", id)
	}
	return info, nil
}
