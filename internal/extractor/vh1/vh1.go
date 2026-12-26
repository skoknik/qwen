// Package vh1 — экстрактор VH1 vh1.com (1-to-1 аналог yt_dlp/extractor/vh1.py).
package vh1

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

func (e *Extractor) Name() string { return "vh1" }

func (e *Extractor) Domains() []string {
	return []string{"vh1.com", "www.vh1.com"}
}

var reVH1ID = regexp.MustCompile(`/(?:episodes|video-clips)/([a-z0-9]{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVH1ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVH1ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID VH1 из %s", u)
	}
	id := m[1]
	apiURL := "https://media.mtvnservices.com/pmt/e1/access/index.html?uri=mgid:arc:episode:vh1.com:" + url.QueryEscape(id) + "&configtype=edge"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("VH1 MTVN API: %w", err)
	}
	return ParseMTVNJSON(raw, id, u.String())
}

type vh1Feed struct {
	Feed struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Items       []struct {
			GUID     string  `json:"guid"`
			Title    string  `json:"title"`
			Duration float64 `json:"duration"`
			Content  string  `json:"content"`
		} `json:"items"`
	} `json:"feed"`
}

// ParseMTVNJSON разбирает JSON-конфиг MTVN для VH1.
func ParseMTVNJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp vh1Feed
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON VH1: %w", err)
	}
	info := &model.VideoInfo{
		ID:          fallbackID,
		Title:       resp.Feed.Title,
		Description: resp.Feed.Description,
		Uploader:    "VH1",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vh1",
	}
	for i, it := range resp.Feed.Items {
		if it.Content == "" {
			continue
		}
		if info.Title == "" {
			info.Title = it.Title
		}
		info.Duration += it.Duration
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("vh1-%d", i),
			URL:      it.Content,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VH1 %s не найдены", fallbackID)
	}
	return info, nil
}
