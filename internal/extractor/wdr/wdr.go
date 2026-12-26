// Package wdr — экстрактор WDR wdr.de (1-to-1 аналог yt_dlp/extractor/wdr.py).
package wdr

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

func (e *Extractor) Name() string { return "wdr" }

func (e *Extractor) Domains() []string {
	return []string{"wdr.de", "www1.wdr.de", "wdrmaus.de", "sportschau.de"}
}

var reWDRID = regexp.MustCompile(`/([a-z0-9-]+-\d+)\.html`)
var reWDRJS = regexp.MustCompile(`mediaObj['"]?\s*:\s*\{\s*['"]?url['"]?\s*:\s*['"](https?://[^'"]+\.js)['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWDRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWDRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID WDR из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка WDR: %w", err)
	}
	jm := reWDRJS.FindSubmatch(page)
	if jm == nil {
		return nil, fmt.Errorf("mediaObj WDR %s не найден", m[1])
	}
	raw, err := opts.Client.GetContext(ctx, string(jm[1]), nil)
	if err != nil {
		return nil, fmt.Errorf("WDR mediaObj: %w", err)
	}
	return ParseMediaObjJSON(raw, m[1], u.String())
}

type wdrMediaObj struct {
	TrackerData struct {
		Title    string  `json:"trackerClipTitle"`
		Duration float64 `json:"trackerClipDuration"`
	} `json:"trackerData"`
	MediaResource struct {
		Dflt struct {
			VideoURL string `json:"videoURL"`
		} `json:"dflt"`
	} `json:"mediaResource"`
}

// ParseMediaObjJSON разбирает JSONP/JSON объект WDR mediaObj.
func ParseMediaObjJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	trimmed := regexp.MustCompile(`^\s*\$mediaObject\.jsonpHelper\.storeAndPlay\(|\);\s*$`).ReplaceAll(data, nil)
	var obj wdrMediaObj
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, fmt.Errorf("разбор JSON WDR: %w", err)
	}
	stream := obj.MediaResource.Dflt.VideoURL
	if stream == "" {
		return nil, fmt.Errorf("поток WDR %s не найден", id)
	}
	if len(stream) >= 2 && stream[:2] == "//" {
		stream = "https:" + stream
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      obj.TrackerData.Title,
		Duration:   obj.TrackerData.Duration,
		Uploader:   "WDR",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "wdr",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
