// Package rts — экстрактор RTS (Radio Télévision Suisse) rts.ch (1-to-1 аналог yt_dlp/extractor/rts.py).
package rts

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

func (e *Extractor) Name() string { return "rts" }

func (e *Extractor) Domains() []string {
	return []string{"rts.ch", "www.rts.ch"}
}

var reRTSID = regexp.MustCompile(`-(\d{6,})\.html|/video/[^/]+-(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RTS из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://www.rts.ch/a/" + id + ".html?f=json/article"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTS API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type rtsMediaResp struct {
	ID       json.Number `json:"id"`
	Title    string      `json:"title"`
	Intro    string      `json:"intro"`
	Duration float64     `json:"duration"`
	Preview  string      `json:"preview_image_url"`
	Streams  struct {
		HLS  string `json:"hls"`
		HDS  string `json:"hds"`
		MP4  string `json:"mp4"`
	} `json:"streams"`
}

// ParseMediaJSON разбирает JSON-метаданные и потоки RTS.ch.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rtsMediaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON RTS: %w", err)
	}
	id := resp.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Intro,
		Duration:    resp.Duration,
		Thumbnail:   resp.Preview,
		Uploader:    "RTS",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rts",
	}
	if resp.Streams.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.Streams.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.Streams.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.Streams.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки RTS %s не найдены", id)
	}
	return info, nil
}
