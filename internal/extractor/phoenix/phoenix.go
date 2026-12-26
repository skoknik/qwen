// Package phoenix — экстрактор Phoenix TV phoenix.de (1-to-1 аналог yt_dlp/extractor/phoenix.py).
package phoenix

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

func (e *Extractor) Name() string { return "phoenix" }

func (e *Extractor) Domains() []string {
	return []string{"phoenix.de", "www.phoenix.de"}
}

var rePhoenixID = regexp.MustCompile(`-a-(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePhoenixID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePhoenixID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Phoenix из %s", u)
	}
	id := m[1]
	apiURL := "https://www.phoenix.de/php/mediaplayer/data/web.php?id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Phoenix API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type phoenixResp struct {
	Basename    string  `json:"basename"`
	Title       string  `json:"title"`
	Subtitle    string  `json:"subtitle"`
	Duration    float64 `json:"duration"`
	TeaserImage string  `json:"teaserimage"`
	Streams     []struct {
		URL     string `json:"url"`
		Quality string `json:"quality"`
		Type    string `json:"type"`
	} `json:"streams"`
}

// ParseMediaJSON разбирает JSON видеоплеера Phoenix.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp phoenixResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Phoenix: %w", err)
	}
	id := resp.Basename
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Subtitle,
		Duration:    resp.Duration,
		Thumbnail:   resp.TeaserImage,
		Uploader:    "phoenix",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "phoenix",
	}
	for i, s := range resp.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if s.Type == "hls" {
			proto = "m3u8"
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("phoenix-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Phoenix %s не найдены", id)
	}
	return info, nil
}
