// Package sina — экстрактор Sina Video (Китай) video.sina.com.cn (1-to-1 аналог yt_dlp/extractor/sina.py).
package sina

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

func (e *Extractor) Name() string { return "sina" }

func (e *Extractor) Domains() []string {
	return []string{"video.sina.com.cn", "sina.com.cn", "news.sina.com.cn", "sports.sina.com.cn"}
}

var reSinaID = regexp.MustCompile(`/(?:p|view|doc)/[^/]*?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSinaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSinaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sina Video из %s", u)
	}
	apiURL := "https://interface.video.sina.com.cn/interface/common/getVideoInfo.php?video_id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sina Video API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type sinaResp struct {
	Data struct {
		VideoID  string  `json:"video_id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Image    string  `json:"image"`
		Videos   []struct {
			Definition string `json:"definition"`
			URL        string `json:"dispatch_result_url"`
		} `json:"videos"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON видео Sina Video API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp sinaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Sina Video: %w", err)
	}
	d := resp.Data
	id := d.VideoID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      d.Title,
		Duration:   d.Duration,
		Thumbnail:  d.Image,
		Uploader:   "Sina Video",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sina",
	}
	for i, v := range d.Videos {
		if v.URL == "" {
			continue
		}
		fid := v.Definition
		if fid == "" {
			fid = fmt.Sprintf("v-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: v.URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sina Video %s не найдены", id)
	}
	return info, nil
}
