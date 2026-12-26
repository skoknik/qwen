// Package iprima — экстрактор Prima+ (Чехия) iprima.cz (1-to-1 аналог yt_dlp/extractor/iprima.py).
package iprima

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

func (e *Extractor) Name() string { return "iprima" }

func (e *Extractor) Domains() []string {
	return []string{"iprima.cz", "www.iprima.cz", "cnn.iprima.cz", "prima.iprima.cz"}
}

var reIPrimaID = regexp.MustCompile(`/(?:porady|serialy|filmy|videa)/[^/?#]+/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIPrimaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIPrimaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID iPrima из %s", u)
	}
	apiURL := "https://api.play-backend.iprima.cz/api/v1/products/id-" + url.PathEscape(m[1]) + "/play"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("iPrima API: %w", err)
	}
	return ParsePlayJSON(raw, m[1], u.String())
}

type iprimaPlay struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	StreamInfos []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"streamInfos"`
}

// ParsePlayJSON разбирает JSON api.play-backend.iprima.cz.
func ParsePlayJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p iprimaPlay
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON iPrima: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    p.Duration,
		Uploader:    "iPrima",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iprima",
	}
	for i, s := range p.StreamInfos {
		if s.URL == "" {
			continue
		}
		proto := "m3u8"
		if s.Type == "DASH" {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("iprima-%d", i), URL: s.URL, ManifestURL: s.URL,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки iPrima %s не найдены", id)
	}
	return info, nil
}
