// Package anvato — экстрактор Anvato MCP (1-to-1 аналог yt_dlp/extractor/anvato.py).
package anvato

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

func (e *Extractor) Name() string { return "anvato" }

func (e *Extractor) Domains() []string {
	return []string{"anvato.net", "w3.cdn.anvato.net", "up.anv.bz", "tkx.apis.anvato.net"}
}

var reAnvatoID = regexp.MustCompile(`(?:/video/|v=)(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAnvatoID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAnvatoID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Anvato из %s", u)
	}
	id := m[1]
	apiURL := "https://tkx.apis.anvato.net/rest/v2/mcp/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Anvato API: %w", err)
	}
	return ParseMCPJSON(raw, id, u.String())
}

type anvatoResp struct {
	VideoID       string  `json:"def_title"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Duration      float64 `json:"duration"`
	PublishedURLs []struct {
		EmbedURL string `json:"embed_url"`
		Format   string `json:"format"`
		Height   int    `json:"height"`
		Width    int    `json:"width"`
	} `json:"published_urls"`
}

// ParseMCPJSON разбирает JSON Anvato Media Control Platform.
func ParseMCPJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp anvatoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Anvato: %w", err)
	}
	title := resp.Title
	if title == "" {
		title = resp.VideoID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Anvato",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "anvato",
	}
	for i, pu := range resp.PublishedURLs {
		if pu.EmbedURL == "" {
			continue
		}
		proto := "https"
		if pu.Format == "m3u8-variant" || pu.Format == "m3u8" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("anv-%d", i),
			URL:      pu.EmbedURL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    pu.Width,
			Height:   pu.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + pu.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Anvato %s не найдены", id)
	}
	return info, nil
}
