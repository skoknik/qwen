// Package baidu — экстрактор Baidu Video / Haokan (Китай) v.baidu.com / haokan.baidu.com (1-to-1 аналог yt_dlp/extractor/baidu.py).
package baidu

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

func (e *Extractor) Name() string { return "baidu" }

func (e *Extractor) Domains() []string {
	return []string{"v.baidu.com", "haokan.baidu.com", "video.baidu.com"}
}

var reBaiduPath = regexp.MustCompile(`/(?:v|watch|show)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBaiduPath.MatchString(u.Path) && u.Query().Get("vid") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	vid := u.Query().Get("vid")
	if vid == "" {
		return nil, fmt.Errorf("не удалось извлечь vid Baidu из %s", u)
	}
	apiURL := "https://haokan.baidu.com/v?vid=" + url.QueryEscape(vid) + "&_format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Baidu Video API: %w", err)
	}
	return ParseVideoJSON(raw, vid, u.String())
}

type baiduResp struct {
	Data struct {
		APIData struct {
			CurVideoMeta struct {
				ID       string  `json:"id"`
				Title    string  `json:"title"`
				Duration float64 `json:"duration"`
				Poster   string  `json:"poster"`
				Author   string  `json:"author"`
				PlayURL  string  `json:"playurl"`
				Clarity  []struct {
					Key   string `json:"key"`
					URL   string `json:"url"`
					Title string `json:"title"`
				} `json:"clarityUrl"`
			} `json:"curVideoMeta"`
		} `json:"apiData"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON видео Baidu Haokan API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp baiduResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Baidu: %w", err)
	}
	m := resp.Data.APIData.CurVideoMeta
	id := m.ID
	if id == "" {
		id = fallbackID
	}
	uploader := m.Author
	if uploader == "" {
		uploader = "Baidu Video"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      m.Title,
		Duration:   m.Duration,
		Thumbnail:  m.Poster,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "baidu",
	}
	for i, c := range m.Clarity {
		if c.URL == "" {
			continue
		}
		fid := c.Key
		if fid == "" {
			fid = fmt.Sprintf("c-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: c.URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 && m.PlayURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: m.PlayURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Baidu %s не найдены", id)
	}
	return info, nil
}
