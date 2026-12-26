// Package mgtv — экстрактор Mango TV mgtv.com (1-to-1 аналог yt_dlp/extractor/mgtv.py).
package mgtv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "mgtv" }

func (e *Extractor) Domains() []string {
	return []string{"mgtv.com", "www.mgtv.com", "w.mgtv.com"}
}

var reMGTVID = regexp.MustCompile(`/b/\d+/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMGTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMGTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MGTV из %s", u)
	}
	id := m[1]
	apiURL := "https://pcweb.api.mgtv.com/player/video?video_id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MGTV API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type mgtvResp struct {
	Code int `json:"code"`
	Data struct {
		Info struct {
			Title    string `json:"title"`
			Desc     string `json:"desc"`
			Duration string `json:"duration"`
			Thumb    string `json:"thumb"`
			Series   string `json:"series"`
		} `json:"info"`
		Stream []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stream"`
		StreamDomain []string `json:"stream_domain"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON pcweb.api.mgtv.com/player/video.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r mgtvResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON MGTV: %w", err)
	}
	dur, _ := strconv.Atoi(r.Data.Info.Duration)
	domain := ""
	if len(r.Data.StreamDomain) > 0 {
		domain = r.Data.StreamDomain[0]
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Data.Info.Title,
		Description: r.Data.Info.Desc,
		Series:      r.Data.Info.Series,
		Duration:    float64(dur),
		Thumbnail:   r.Data.Info.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mgtv",
	}
	for i, s := range r.Data.Stream {
		if s.URL == "" {
			continue
		}
		full := s.URL
		if domain != "" && full[0] == '/' {
			full = domain + full
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mgtv-%d", i),
			URL:      full,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 + i*100,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MGTV %s не найдены", id)
	}
	return info, nil
}
