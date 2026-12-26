// Package francetv — экстрактор France.tv (1-to-1 аналог yt_dlp/extractor/francetv.py).
package francetv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "francetv" }

func (e *Extractor) Domains() []string {
	return []string{"france.tv", "francetvinfo.fr"}
}

var (
	reFrancePath = regexp.MustCompile(`\.html$`)
	reVideoUUID  = regexp.MustCompile(`"videoId"\s*:\s*"([a-f0-9-]{16,})"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFrancePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы france.tv: %w", err)
	}
	m := reVideoUUID.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("не найден videoId France.tv на %s", u)
	}
	vid := string(m[1])
	apiURL := "https://k7.ftven.fr/videos/" + vid + "?country_code=FR&os=web"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("France.tv K7 API: %w", err)
	}
	return ParseK7JSON(raw, vid, u.String())
}

type franceK7 struct {
	Video struct {
		URL    string `json:"url"`
		Format string `json:"format"`
		Token  string `json:"token"`
	} `json:"video"`
	Meta struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		ImageURL string `json:"image_url"`
		Duration int    `json:"duration"`
	} `json:"meta"`
}

// ParseK7JSON разбирает ответ k7.ftven.fr/videos/<uuid>.
func ParseK7JSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var k franceK7
	if err := json.Unmarshal(data, &k); err != nil {
		return nil, fmt.Errorf("разбор JSON France.tv: %w", err)
	}
	id := k.Meta.ID
	if id == "" {
		id = fallbackID
	}
	if k.Video.URL == "" {
		return nil, fmt.Errorf("поток France.tv %s не найден", id)
	}
	proto := "m3u8"
	if strings.EqualFold(k.Video.Format, "dash") || strings.Contains(k.Video.URL, ".mpd") {
		proto = "dash"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      k.Meta.Title,
		Thumbnail:  k.Meta.ImageURL,
		Duration:   float64(k.Meta.Duration),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "francetv",
		Formats: []model.Format{{
			ID:       "ftv-" + proto,
			URL:      k.Video.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
