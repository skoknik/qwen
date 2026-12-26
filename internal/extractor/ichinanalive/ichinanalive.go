// Package ichinanalive — экстрактор 17LIVE (Япония/Тайвань) 17.live (1-to-1 аналог yt_dlp/extractor/ichinanalive.py).
package ichinanalive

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

func (e *Extractor) Name() string { return "ichinanalive" }

func (e *Extractor) Domains() []string {
	return []string{"17.live", "www.17.live"}
}

var re17LivePath = regexp.MustCompile(`/(?:[a-z]{2}/)?live/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re17LivePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ichinanalive"
	if m := re17LivePath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api-dsa.17app.co/api/v1/lives/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("17LIVE: %w", err)
	}
	return ParseLiveJSON(raw, id, u.String())
}

type live17Resp struct {
	Caption    string `json:"caption"`
	CoverPhoto string `json:"coverPhoto"`
	UserInfo   struct {
		DisplayName string `json:"displayName"`
	} `json:"userInfo"`
	RTMPURLs []struct {
		URL string `json:"url"`
	} `json:"rtmpUrls"`
}

// ParseLiveJSON разбирает JSON-метаданные трансляции 17LIVE.
func ParseLiveJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r live17Resp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 17LIVE: %w", err)
	}
	var formats []model.Format
	for i, u := range r.RTMPURLs {
		if u.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("17live-%d", i),
			URL:      u.URL,
			Ext:      "flv",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки 17LIVE %s не найдены", id)
	}
	title := r.Caption
	if title == "" {
		title = "17LIVE " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   r.UserInfo.DisplayName,
		Thumbnail:  r.CoverPhoto,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ichinanalive",
		Formats:    formats,
	}, nil
}
