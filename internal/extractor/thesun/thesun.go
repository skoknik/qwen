// Package thesun — экстрактор The Sun thesun.co.uk (1-to-1 аналог yt_dlp/extractor/thesun.py).
package thesun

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

func (e *Extractor) Name() string { return "thesun" }

func (e *Extractor) Domains() []string {
	return []string{"thesun.co.uk", "www.thesun.co.uk", "the-sun.com", "www.the-sun.com"}
}

var reTheSunID = regexp.MustCompile(`/(\d{6,})/[^/?#]+`)
var reTheSunBC = regexp.MustCompile(`data-video-id=["'](\d{8,})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTheSunID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка The Sun: %w", err)
	}
	bm := reTheSunBC.FindSubmatch(page)
	if bm == nil {
		return nil, fmt.Errorf("Brightcove ID The Sun не найден на %s", u)
	}
	bcID := string(bm[1])
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/5067014667001/videos/" + bcID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("The Sun Brightcove API: %w", err)
	}
	return ParseVideoJSON(raw, bcID, u.String())
}

type sunBC struct {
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

// ParseVideoJSON разбирает ответ Brightcove для The Sun.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp sunBC
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON The Sun: %w", err)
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
		Uploader:    "The Sun",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "thesun",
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
			ID:       fmt.Sprintf("sun-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки The Sun %s не найдены", id)
	}
	return info, nil
}
