// Package fancode — экстрактор FanCode (Индия) fancode.com (1-to-1 аналог yt_dlp/extractor/fancode.py).
package fancode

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

func (e *Extractor) Name() string { return "fancode" }

func (e *Extractor) Domains() []string {
	return []string{"fancode.com", "www.fancode.com"}
}

var reFanCodeID = regexp.MustCompile(`/(?:video|match|live)/[^/]*?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFanCodeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFanCodeID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FanCode из %s", u)
	}
	apiURL := "https://www.fancode.com/graphql?mediaId=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FanCode API: %w", err)
	}
	return ParseMediaJSON(raw, m[1], u.String())
}

type fanCodeResp struct {
	Data struct {
		Media struct {
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Thumbnail   string  `json:"thumbnail"`
			Streams     []struct {
				ID   string `json:"id"`
				URL  string `json:"url"`
				Type string `json:"type"`
			} `json:"streams"`
		} `json:"media"`
	} `json:"data"`
}

// ParseMediaJSON разбирает JSON GraphQL ответа FanCode.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp fanCodeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON FanCode: %w", err)
	}
	m := resp.Data.Media
	id := m.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Thumbnail,
		Uploader:    "FanCode",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "fancode",
	}
	for i, s := range m.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.ID
		if fid == "" {
			fid = fmt.Sprintf("stream-%d", i)
		}
		proto := "m3u8"
		manifest := s.URL
		if s.Type == "dash" {
			proto = "http_dash_segments"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: s.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки FanCode %s не найдены", id)
	}
	return info, nil
}
