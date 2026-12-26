// Package condenast — экстрактор Condé Nast / CNE (Wired, Vogue, GQ, Vanity Fair, New Yorker, Ars Technica) (1-to-1 аналог yt_dlp/extractor/condenast.py).
package condenast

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

func (e *Extractor) Name() string { return "condenast" }

func (e *Extractor) Domains() []string {
	return []string{
		"video.wired.com", "www.wired.com",
		"video.vogue.com", "www.vogue.com",
		"video.gq.com", "www.gq.com",
		"video.vanityfair.com", "www.vanityfair.com",
		"video.newyorker.com", "www.newyorker.com",
		"video.bonappetit.com", "www.bonappetit.com",
		"video.cntraveler.com", "www.cntraveler.com",
		"player.cnevids.com",
	}
}

var reCNPath = regexp.MustCompile(`/watch/([^/?#]+)|/embed/([0-9a-f]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCNPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Condé Nast из %s", u)
	}
	slug := m[1]
	if slug == "" {
		slug = m[2]
	}
	apiURL := "https://player.cnevids.com/embed-api.json?videoId=" + url.QueryEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Condé Nast API: %w", err)
	}
	return ParseEmbedJSON(raw, slug, u.String())
}

type cnResp struct {
	Video struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		PosterFrame string  `json:"poster_frame"`
		Sources     []struct {
			Type string `json:"type"`
			Src  string `json:"src"`
		} `json:"sources"`
	} `json:"video"`
}

// ParseEmbedJSON разбирает JSON CNE embed API.
func ParseEmbedJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cnResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Condé Nast: %w", err)
	}
	v := resp.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.PosterFrame,
		Uploader:    "Condé Nast",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "condenast",
	}
	for i, s := range v.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		quality := 10720 - i*50
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
			quality = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("cne-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Condé Nast %s не найдены", id)
	}
	return info, nil
}
