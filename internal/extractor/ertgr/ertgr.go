// Package ertgr — экстрактор ERTFLIX (Греция) ertflix.gr (1-to-1 аналог yt_dlp/extractor/ertgr.py).
package ertgr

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

func (e *Extractor) Name() string { return "ertgr" }

func (e *Extractor) Domains() []string {
	return []string{"ertflix.gr", "www.ertflix.gr", "ert.gr", "www.ert.gr"}
}

var reERTID = regexp.MustCompile(`/(?:vod|series|en/vod)/([A-Za-z0-9._-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reERTID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reERTID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь codename ERTFLIX из %s", u)
	}
	apiURL := "https://api.app.ertflix.gr/v1/Player/AcquireContent?platformCodename=www&deviceKey=web&codename=" + url.QueryEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ERTFLIX API: %w", err)
	}
	return ParseAcquireJSON(raw, m[1], u.String())
}

type ertResp struct {
	MediaFiles []struct {
		RoleName string `json:"RoleName"`
		Formats  []struct {
			URL      string `json:"Url"`
			Protocol string `json:"Protocol"`
		} `json:"Formats"`
	} `json:"MediaFiles"`
	Title       string  `json:"Title"`
	Description string  `json:"Description"`
	Duration    float64 `json:"DurationSeconds"`
}

// ParseAcquireJSON разбирает JSON ERTFLIX AcquireContent.
func ParseAcquireJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r ertResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON ERTFLIX: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Uploader:    "ERTFLIX",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ertgr",
	}
	idx := 0
	for _, mf := range r.MediaFiles {
		for _, f := range mf.Formats {
			if f.URL == "" {
				continue
			}
			proto := "m3u8"
			if f.Protocol == "DASH" {
				proto = "dash"
			}
			info.Formats = append(info.Formats, model.Format{
				ID: fmt.Sprintf("ert-%d", idx), URL: f.URL, ManifestURL: f.URL,
				Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
			})
			idx++
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ERTFLIX %s не найдены", id)
	}
	return info, nil
}
