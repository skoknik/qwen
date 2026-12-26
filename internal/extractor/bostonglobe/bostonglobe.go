// Package bostonglobe — экстрактор The Boston Globe (1-to-1 аналог yt_dlp/extractor/bostonglobe.py).
package bostonglobe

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

func (e *Extractor) Name() string { return "bostonglobe" }

func (e *Extractor) Domains() []string {
	return []string{"bostonglobe.com", "www.bostonglobe.com"}
}

var reBGPath = regexp.MustCompile(`/\d{4}/\d{2}/\d{2}/[^?#]+`)
var reBGBC = regexp.MustCompile(`data-video-id=["'](\d{8,})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBGPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Boston Globe: %w", err)
	}
	m := reBGBC.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("Brightcove ID Boston Globe не найден на %s", u)
	}
	bcID := string(m[1])
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/245991542/videos/" + bcID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Boston Globe Brightcove API: %w", err)
	}
	return ParseVideoJSON(raw, bcID, u.String())
}

type bgResp struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParseVideoJSON разбирает Brightcove JSON для The Boston Globe.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bgResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Boston Globe: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Name,
		Description: resp.Description,
		Duration:    resp.DurationMS / 1000.0,
		Thumbnail:   resp.Poster,
		Uploader:    "The Boston Globe",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bostonglobe",
	}
	for i, s := range resp.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("bg-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Boston Globe %s не найдены", id)
	}
	return info, nil
}
