// Package bibeltv — экстрактор Bibel TV bibeltv.de (1-to-1 аналог yt_dlp/extractor/bibeltv.py).
package bibeltv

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

func (e *Extractor) Name() string { return "bibeltv" }

func (e *Extractor) Domains() []string {
	return []string{"bibeltv.de", "www.bibeltv.de"}
}

var reBibelTVPath = regexp.MustCompile(`/mediathek/videos/(\d+)(?:-[a-zA-Z0-9_-]+)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBibelTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "bibeltv"
	if m := reBibelTVPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("BibelTV: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reBibelNextData = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type bibelNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string  `json:"id"`
				Name        string  `json:"name"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				PosterURL   string  `json:"posterUrl"`
				URLs        []struct {
					URL  string `json:"url"`
					Type string `json:"type"`
				} `json:"urls"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParsePageHTML разбирает __NEXT_DATA__ страницы Bibel TV Mediathek.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reBibelNextData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные BibelTV %s не найдены", id)
	}
	var payload bibelNextData
	if err := json.Unmarshal([]byte(m[1]), &payload); err != nil {
		return nil, fmt.Errorf("разбор JSON BibelTV: %w", err)
	}
	v := payload.Props.PageProps.Video
	var formats []model.Format
	for i, src := range v.URLs {
		if src.URL == "" {
			continue
		}
		ext := "mp4"
		proto := "https"
		if src.Type == "application/x-mpegURL" {
			ext = "m3u8"
			proto = "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("bibeltv-%d", i),
			URL:      src.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10800 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки BibelTV %s не найдены", id)
	}
	title := v.Name
	if title == "" {
		title = "BibelTV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.PosterURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bibeltv",
		Formats:     formats,
	}, nil
}
