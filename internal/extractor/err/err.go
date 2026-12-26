// Package err — экстрактор ERR / Jupiter (Эстонское общественное телерадиовещание) err.ee (1-to-1 аналог yt_dlp/extractor/err.py).
package err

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

func (e *Extractor) Name() string { return "err" }

func (e *Extractor) Domains() []string {
	return []string{"err.ee", "www.err.ee", "jupiter.err.ee", "etv.err.ee", "vikerraadio.err.ee", "r2.err.ee"}
}

var reERRID = regexp.MustCompile(`/(\d{6,})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reERRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reERRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ERR из %s", u)
	}
	id := m[1]
	apiURL := "https://services.err.ee/api/v2/vodContent/getContentPageData?contentId=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ERR API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type errContentResp struct {
	Data struct {
		MainContent struct {
			ID          json.Number `json:"id"`
			Heading     string      `json:"heading"`
			Lead        string      `json:"lead"`
			Duration    float64     `json:"duration"`
			Medias      []struct {
				Src struct {
					HLS  string `json:"hls"`
					DASH string `json:"dash"`
					File string `json:"file"`
				} `json:"src"`
				Subtitles []struct {
					Srclang string `json:"srclang"`
					Src     string `json:"src"`
				} `json:"subtitles"`
			} `json:"medias"`
		} `json:"mainContent"`
	} `json:"data"`
}

// ParseContentJSON разбирает ответ getContentPageData API ERR.ee.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp errContentResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON ERR: %w", err)
	}
	mc := resp.Data.MainContent
	id := mc.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       mc.Heading,
		Description: mc.Lead,
		Duration:    mc.Duration,
		Uploader:    "ERR",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "err",
	}
	for i, media := range mc.Medias {
		if media.Src.HLS != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("hls-%d", i),
				URL:      media.Src.HLS,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		if media.Src.DASH != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("dash-%d", i),
				URL:      media.Src.DASH,
				Ext:      "mp4",
				Protocol: "dash",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		if media.Src.File != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("file-%d", i),
				URL:      media.Src.File,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
		for _, sub := range media.Subtitles {
			if sub.Src != "" {
				info.Subtitles = append(info.Subtitles, model.Subtitle{
					Lang: sub.Srclang,
					URL:  sub.Src,
					Ext:  "vtt",
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ERR %s не найдены", id)
	}
	return info, nil
}
