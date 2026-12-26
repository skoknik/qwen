// Package bloomberg — экстрактор Bloomberg bloomberg.com (1-to-1 аналог yt_dlp/extractor/bloomberg.py).
package bloomberg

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

func (e *Extractor) Name() string { return "bloomberg" }

func (e *Extractor) Domains() []string {
	return []string{"bloomberg.com"}
}

var (
	reBloombergPath = regexp.MustCompile(`/(?:news/videos|video)/[^/]+`)
	reBmmrID        = regexp.MustCompile(`"bmmrId"\s*:\s*"([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBloombergPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы bloomberg.com: %w", err)
	}
	m := reBmmrID.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("не найден bmmrId Bloomberg на %s", u)
	}
	bmmrID := string(m[1])
	apiURL := "https://www.bloomberg.com/multimedia/api/embed?id=" + url.QueryEscape(bmmrID)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bloomberg embed API: %w", err)
	}
	return ParseEmbedJSON(raw, bmmrID, u.String())
}

type bloombergEmbed struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
	Streams  []struct {
		URL  string `json:"url"`
		Mux  string `json:"muxing_format"`
	} `json:"streams"`
}

// ParseEmbedJSON разбирает JSON-ответ bloomberg.com/multimedia/api/embed?id=...
func ParseEmbedJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var e bloombergEmbed
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("разбор JSON Bloomberg: %w", err)
	}
	id := e.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      e.Title,
		Duration:   float64(e.Duration) / 1000,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bloomberg",
	}
	for i, s := range e.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if s.Mux == "TS" || regexp.MustCompile(`\.m3u8`).MatchString(s.URL) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bbg-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Bloomberg %s не найдены", id)
	}
	return info, nil
}
