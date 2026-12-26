// Package naver — экстрактор Naver TV tv.naver.com / now.naver.com (1-to-1 аналог yt_dlp/extractor/naver.py).
package naver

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

func (e *Extractor) Name() string { return "naver" }

func (e *Extractor) Domains() []string {
	return []string{"tv.naver.com", "m.tv.naver.com", "now.naver.com", "sports.news.naver.com"}
}

var reNaverID = regexp.MustCompile(`/(?:v|embed|l)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNaverID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNaverID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Naver TV из %s", u)
	}
	id := m[1]
	apiURL := "https://apis.naver.com/rmcnmv/rmcnmv/vod/play/v2.0/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Naver VOD API: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type naverPlay struct {
	Meta struct {
		Subject string `json:"subject"`
		User    struct {
			Name string `json:"name"`
		} `json:"user"`
		Cover struct {
			Source string `json:"source"`
		} `json:"cover"`
	} `json:"meta"`
	Videos struct {
		List []struct {
			ID       string  `json:"id"`
			Source   string  `json:"source"`
			Duration float64 `json:"duration"`
			Encoding struct {
				Name   string `json:"name"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"encodingOption"`
		} `json:"list"`
	} `json:"videos"`
}

// ParsePlayJSON разбирает JSON apis.naver.com/rmcnmv/rmcnmv/vod/play/v2.0.
func ParsePlayJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p naverPlay
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Naver: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Meta.Subject,
		Uploader:   p.Meta.User.Name,
		Thumbnail:  p.Meta.Cover.Source,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "naver",
	}
	for i, v := range p.Videos.List {
		if v.Source == "" {
			continue
		}
		if info.Duration == 0 && v.Duration > 0 {
			info.Duration = v.Duration
		}
		fid := v.Encoding.Name
		if fid == "" {
			fid = fmt.Sprintf("naver-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      v.Source,
			Ext:      "mp4",
			Protocol: "https",
			Width:    v.Encoding.Width,
			Height:   v.Encoding.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + v.Encoding.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Naver %s не найдены", id)
	}
	return info, nil
}
