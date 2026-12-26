// Package eporner — экстрактор Eporner eporner.com (1-to-1 аналог yt_dlp/extractor/eporner.py).
package eporner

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

func (e *Extractor) Name() string { return "eporner" }

func (e *Extractor) Domains() []string {
	return []string{"eporner.com", "www.eporner.com"}
}

var reEPID = regexp.MustCompile(`/(?:video-|hd-porn/|embed/)([A-Za-z0-9]+)`)
var reEPHash = regexp.MustCompile(`hash\s*=\s*['"]([0-9a-f]{32})['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reEPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Eporner из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Eporner: %w", err)
	}
	hm := reEPHash.FindSubmatch(page)
	if hm == nil {
		return nil, fmt.Errorf("хеш потока Eporner %s не найден", id)
	}
	apiURL := fmt.Sprintf("https://www.eporner.com/xhr/video/%s?hash=%s&fallback=1", id, string(hm[1]))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Eporner API: %w", err)
	}
	return ParseSourcesJSON(raw, id, u.String())
}

type epResp struct {
	Sources struct {
		MP4 map[string]struct {
			Src string `json:"src"`
		} `json:"mp4"`
		HLS map[string]struct {
			Src string `json:"src"`
		} `json:"hls"`
	} `json:"sources"`
}

// ParseSourcesJSON разбирает JSON XHR-источников Eporner.
func ParseSourcesJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp epResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Eporner: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Eporner " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "eporner",
	}
	for label, s := range resp.Sources.HLS {
		if s.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls-" + label,
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for label, s := range resp.Sources.MP4 {
		if s.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-" + label,
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Eporner %s не найдены", id)
	}
	return info, nil
}
