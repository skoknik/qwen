// Package imdb — экстрактор IMDb Trailers & Videos (1-to-1 аналог yt_dlp/extractor/imdb.py).
package imdb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "imdb" }

func (e *Extractor) Domains() []string {
	return []string{"imdb.com", "m.imdb.com"}
}

var (
	reVideoID  = regexp.MustCompile(`/video/(vi\d+)`)
	reNextData = regexp.MustCompile(`<script[^>]+id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь IMDb video ID из %s", u)
	}
	id := m[1]
	body, err := extractor.DownloadWebpage(ctx, "https://www.imdb.com/video/"+id+"/", opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы IMDb: %w", err)
	}
	return ParseHTML(body, id, u.String())
}

type imdbNextData struct {
	Props struct {
		PageProps struct {
			VideoPlaybackData struct {
				Video struct {
					ID   string `json:"id"`
					Name struct {
						Value string `json:"value"`
					} `json:"name"`
					Runtime struct {
						Value float64 `json:"value"`
					} `json:"runtime"`
					Thumbnail struct {
						URL string `json:"url"`
					} `json:"thumbnail"`
					PlaybackURLs []struct {
						DisplayName struct {
							Value string `json:"value"`
						} `json:"displayName"`
						URL      string `json:"url"`
						MimeType string `json:"videoMimeType"`
					} `json:"playbackURLs"`
				} `json:"video"`
			} `json:"videoPlaybackData"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseHTML извлекает потоки IMDb из __NEXT_DATA__.
func ParseHTML(body, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reNextData.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ не найден на странице IMDb")
	}
	var nd imdbNextData
	if err := json.Unmarshal([]byte(m[1]), &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON IMDb: %w", err)
	}
	v := nd.Props.PageProps.VideoPlaybackData.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Name.Value,
		Duration:   v.Runtime.Value,
		Thumbnail:  v.Thumbnail.URL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "imdb",
	}
	for i, pu := range v.PlaybackURLs {
		if pu.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(strings.ToLower(pu.MimeType), "m3u8") || strings.Contains(pu.URL, ".m3u8") {
			proto = "m3u8"
		}
		h, _ := strconv.Atoi(strings.TrimSuffix(strings.ToLower(pu.DisplayName.Value), "p"))
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", pu.DisplayName.Value, i),
			URL:      pu.URL,
			Ext:      "mp4",
			MIMEType: pu.MimeType,
			Protocol: proto,
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
			Label:    pu.DisplayName.Value,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки IMDb %s не найдены", id)
	}
	return info, nil
}
