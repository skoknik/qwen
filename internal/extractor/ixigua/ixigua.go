// Package ixigua — экстрактор Xigua Video ixigua.com (1-to-1 аналог yt_dlp/extractor/ixigua.py).
package ixigua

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

func (e *Extractor) Name() string { return "ixigua" }

func (e *Extractor) Domains() []string {
	return []string{"ixigua.com", "www.ixigua.com", "m.ixigua.com"}
}

var reIxiguaID = regexp.MustCompile(`/(?:i|embed\?group_id=)?(\d{15,})`)
var reIxiguaSSR = regexp.MustCompile(`window\._SSR_HYDRATED_DATA\s*=\s*(\{.+?\})</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIxiguaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIxiguaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Ixigua из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Ixigua: %w", err)
	}
	sm := reIxiguaSSR.FindSubmatch(page)
	if sm == nil {
		return nil, fmt.Errorf("SSR-данные Ixigua %s не найдены", id)
	}
	return ParseHydratedJSON(sm[1], id, u.String())
}

type ixiguaResp struct {
	AnyVideo struct {
		GidInformation struct {
			PackerData struct {
				Video struct {
					Title         string  `json:"title"`
					VideoDuration float64 `json:"video_duration"`
					PosterURL     string  `json:"poster_url"`
					UserInfo      struct {
						Name string `json:"name"`
					} `json:"user_info"`
					VideoResource struct {
						Normal struct {
							VideoList map[string]struct {
								MainURL string `json:"main_url"`
								VHeight int    `json:"vheight"`
							} `json:"video_list"`
						} `json:"normal"`
					} `json:"videoResource"`
				} `json:"video"`
			} `json:"packerData"`
		} `json:"gidInformation"`
	} `json:"anyVideo"`
}

// ParseHydratedJSON разбирает JSON _SSR_HYDRATED_DATA Xigua Video.
func ParseHydratedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp ixiguaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Ixigua: %w", err)
	}
	v := resp.AnyVideo.GidInformation.PackerData.Video
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.VideoDuration,
		Thumbnail:  v.PosterURL,
		Uploader:   v.UserInfo.Name,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ixigua",
	}
	for label, item := range v.VideoResource.Normal.VideoList {
		if item.MainURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       label,
			URL:      item.MainURL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   item.VHeight,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + item.VHeight,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Ixigua %s не найдены", id)
	}
	return info, nil
}
