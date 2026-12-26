// Package drtv — экстрактор DR TV dr.dk/drtv (1-to-1 аналог yt_dlp/extractor/drtv.py).
package drtv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "drtv" }

func (e *Extractor) Domains() []string {
	return []string{"dr.dk", "www.dr.dk"}
}

var reDRTVID = regexp.MustCompile(`/drtv/(?:se|episode|program)/[^/]+_(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDRTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDRTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID DRTV из %s", u)
	}
	id := m[1]
	apiURL := "https://production-cdn.dr-massive.com/api/items/" + id + "?device=web_browser&expand=all"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("DRTV API: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type drtvItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	Streams     []struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"streams"`
}

// ParseItemJSON разбирает JSON-эпизод DRTV API.
func ParseItemJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var it drtvItem
	if err := json.Unmarshal(data, &it); err != nil {
		return nil, fmt.Errorf("разбор JSON DRTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Title,
		Description: it.Description,
		Duration:    float64(it.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "drtv",
	}
	for i, s := range it.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.URL, ".m3u8") || strings.EqualFold(s.Format, "hls") {
			proto = "m3u8"
		} else if strings.Contains(s.URL, ".mpd") || strings.EqualFold(s.Format, "dash") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("drtv-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки DRTV %s не найдены", id)
	}
	return info, nil
}
