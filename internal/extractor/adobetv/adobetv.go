// Package adobetv — экстрактор Adobe TV video.tv.adobe.com (1-to-1 аналог yt_dlp/extractor/adobetv.py).
package adobetv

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

func (e *Extractor) Name() string { return "adobetv" }

func (e *Extractor) Domains() []string {
	return []string{"tv.adobe.com", "video.tv.adobe.com"}
}

var reAdobeTVID = regexp.MustCompile(`/v/(\d+)`)
var reAdobeTVData = regexp.MustCompile(`var\s+bridge\s*=\s*(\{.+?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAdobeTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAdobeTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Adobe TV из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Adobe TV: %w", err)
	}
	dm := reAdobeTVData.FindSubmatch(page)
	if dm == nil {
		return nil, fmt.Errorf("метаданные Adobe TV %s не найдены", id)
	}
	return ParseBridgeJSON(dm[1], id, u.String())
}

type adobeResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Sources     []struct {
		Src    string `json:"src"`
		Height int    `json:"height"`
		Label  string `json:"label"`
	} `json:"sources"`
}

// ParseBridgeJSON разбирает JSON плеера Adobe TV.
func ParseBridgeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp adobeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Adobe TV: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Adobe TV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "adobetv",
	}
	for i, s := range resp.Sources {
		if s.Src == "" {
			continue
		}
		fid := s.Label
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: "https",
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Adobe TV %s не найдены", id)
	}
	return info, nil
}
