// Package bfmtv — экстрактор BFM TV bfmtv.com (1-to-1 аналог yt_dlp/extractor/bfmtv.py).
package bfmtv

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

func (e *Extractor) Name() string { return "bfmtv" }

func (e *Extractor) Domains() []string {
	return []string{"bfmtv.com", "www.bfmtv.com", "rmcsport.bfmtv.com", "rmc.bfmtv.com"}
}

var reBFMID = regexp.MustCompile(`_(VN|VD)-(\d+)\.html`)
var reBFMBC = regexp.MustCompile(`video_id=["'](\d{8,})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBFMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка BFMTV: %w", err)
	}
	bm := reBFMBC.FindSubmatch(page)
	if bm == nil {
		return nil, fmt.Errorf("Brightcove ID BFMTV не найден на %s", u)
	}
	bcID := string(bm[1])
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/876450610001/videos/" + bcID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BFMTV Brightcove API: %w", err)
	}
	return ParseVideoJSON(raw, bcID, u.String())
}

type bfmResp struct {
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

// ParseVideoJSON разбирает Brightcove JSON для BFM TV.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bfmResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON BFMTV: %w", err)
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
		Uploader:    "BFM TV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bfmtv",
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
			ID:       fmt.Sprintf("bfm-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BFMTV %s не найдены", id)
	}
	return info, nil
}
