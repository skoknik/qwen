// Package redgifs — экстрактор RedGifs redgifs.com (1-to-1 аналог yt_dlp/extractor/redgifs.py).
package redgifs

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

func (e *Extractor) Name() string { return "redgifs" }

func (e *Extractor) Domains() []string {
	return []string{"redgifs.com", "www.redgifs.com", "v3.redgifs.com"}
}

var reRedGifsID = regexp.MustCompile(`/(?:watch|ifr)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRedGifsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRedGifsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RedGifs из %s", u)
	}
	id := m[1]
	apiURL := "https://api.redgifs.com/v2/gifs/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RedGifs API: %w", err)
	}
	return ParseGifJSON(raw, id, u.String())
}

type redgifsResp struct {
	Gif struct {
		ID       string            `json:"id"`
		UserName string            `json:"userName"`
		Duration float64           `json:"duration"`
		Width    int               `json:"width"`
		Height   int               `json:"height"`
		Views    int64             `json:"views"`
		Likes    int64             `json:"likes"`
		HasAudio bool              `json:"hasAudio"`
		URLs     map[string]string `json:"urls"`
	} `json:"gif"`
}

// ParseGifJSON разбирает JSON api.redgifs.com/v2/gifs/<id>.
func ParseGifJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp redgifsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON RedGifs: %w", err)
	}
	g := resp.Gif
	id := g.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      id,
		Uploader:   g.UserName,
		Duration:   g.Duration,
		ViewCount:  g.Views,
		LikeCount:  g.Likes,
		Thumbnail:  g.URLs["poster"],
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "redgifs",
	}
	for _, key := range []string{"sd", "hd"} {
		streamURL := g.URLs[key]
		if streamURL == "" {
			continue
		}
		q := 10480
		if key == "hd" {
			q = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       key,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    g.Width,
			Height:   g.Height,
			HasVideo: true,
			HasAudio: g.HasAudio,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RedGifs %s не найдены", id)
	}
	return info, nil
}
