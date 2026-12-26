// Package sbscokr — экстрактор SBS Korea programs.sbs.co.kr / play.sbs.co.kr (1-to-1 аналог yt_dlp/extractor/sbscokr.py).
package sbscokr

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

func (e *Extractor) Name() string { return "sbscokr" }

func (e *Extractor) Domains() []string {
	return []string{"programs.sbs.co.kr", "play.sbs.co.kr", "allvod.sbs.co.kr", "sbs.co.kr"}
}

var reSBSKRID = regexp.MustCompile(`/clip/([A-Z0-9]+)|/vod/([A-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSBSKRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "sbscokr"
	if m := reSBSKRID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://apis.sbs.co.kr/play-api/1.0/sbs_vodall/" + url.PathEscape(id) + "?protocol=hls"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SBS Korea API: %w", err)
	}
	return ParseVodJSON(raw, id, u.String())
}

type sbsVod struct {
	VOD struct {
		Info struct {
			ContentID   string  `json:"contentid"`
			Title       string  `json:"title"`
			Description string  `json:"synopsis"`
			Duration    float64 `json:"duration"`
			Thumbnail   string  `json:"thumbimg"`
		} `json:"info"`
		Source struct {
			MediaSource struct {
				MediaURL string `json:"mediaurl"`
			} `json:"mediasource"`
		} `json:"source"`
	} `json:"vod"`
}

// ParseVodJSON разбирает JSON SBS Korea play-api.
func ParseVodJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v sbsVod
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON SBS Korea: %w", err)
	}
	src := v.VOD.Source.MediaSource.MediaURL
	if src == "" {
		return nil, fmt.Errorf("поток SBS Korea %s не найден", id)
	}
	if v.VOD.Info.ContentID != "" {
		id = v.VOD.Info.ContentID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.VOD.Info.Title,
		Description: v.VOD.Info.Description,
		Duration:    v.VOD.Info.Duration,
		Thumbnail:   v.VOD.Info.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sbscokr",
		Formats: []model.Format{{
			ID:       "sbskr-hls",
			URL:      src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
