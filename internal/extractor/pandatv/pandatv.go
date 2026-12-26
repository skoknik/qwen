// Package pandatv — экстрактор PandaTV pandalive.co.kr (1-to-1 аналог yt_dlp/extractor/pandatv.py).
package pandatv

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

func (e *Extractor) Name() string { return "pandatv" }

func (e *Extractor) Domains() []string {
	return []string{"pandalive.co.kr", "www.pandalive.co.kr"}
}

var rePandaID = regexp.MustCompile(`/live/play/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePandaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pandatv"
	if m := rePandaID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.pandalive.co.kr/v1/live/play?userId=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PandaTV: %w", err)
	}
	return ParsePlayJSON(raw, id, u.String())
}

type pandaPlay struct {
	Media struct {
		Title   string `json:"title"`
		UserIdx string `json:"userNick"`
		Thumb   string `json:"thumbUrl"`
	} `json:"media"`
	PlayList struct {
		HLS []struct {
			URL string `json:"url"`
		} `json:"hls"`
	} `json:"PlayList"`
}

// ParsePlayJSON разбирает JSON-потоки трансляции PandaTV.
func ParsePlayJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var p pandaPlay
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON PandaTV: %w", err)
	}
	var formats []model.Format
	for i, h := range p.PlayList.HLS {
		if h.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("pandatv-hls-%d", i),
			URL:      h.URL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки PandaTV %s не найдены", id)
	}
	title := p.Media.Title
	if title == "" {
		title = "PandaTV " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   p.Media.UserIdx,
		Thumbnail:  p.Media.Thumb,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pandatv",
		Formats:    formats,
	}, nil
}
