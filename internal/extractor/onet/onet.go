// Package onet — экстрактор Onet.pl (Польша) onet.pl / vod.pl (1-to-1 аналог yt_dlp/extractor/onet.py).
package onet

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

func (e *Extractor) Name() string { return "onet" }

func (e *Extractor) Domains() []string {
	return []string{"onet.pl", "www.onet.pl", "video.onet.pl", "wiadomosci.onet.pl", "przegladsportowy.onet.pl"}
}

var reOnetID = regexp.MustCompile(`/([0-9a-zA-Z]{6,10})(?:$|[/?#])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOnetID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOnetID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Onet из %s", u)
	}
	apiURL := "https://qi.ckm.onetapi.pl/?body[id]=" + m[1] + "&body[jsonrpc]=2.0&body[method]=get_asset_detail"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Onet API: %w", err)
	}
	return ParseAssetJSON(raw, m[1], u.String())
}

type onetResp struct {
	Result struct {
		Zero struct {
			Meta struct {
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Length      float64 `json:"length"`
			} `json:"meta"`
			Formats struct {
				Wideo struct {
					MP4 []struct {
						URL             string `json:"url"`
						VerticalRes     int    `json:"vertical_resolution"`
					} `json:"mp4"`
				} `json:"wideo"`
			} `json:"formats"`
		} `json:"0"`
	} `json:"result"`
}

// ParseAssetJSON разбирает JSON-RPC ответ qi.ckm.onetapi.pl.
func ParseAssetJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r onetResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Onet: %w", err)
	}
	z := r.Result.Zero
	info := &model.VideoInfo{
		ID:          id,
		Title:       z.Meta.Title,
		Description: z.Meta.Description,
		Duration:    z.Meta.Length,
		Uploader:    "Onet",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "onet",
	}
	for i, v := range z.Formats.Wideo.MP4 {
		if v.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("onet-%d", i), URL: v.URL,
			Ext: "mp4", Protocol: "https", Height: v.VerticalRes, HasVideo: true, HasAudio: true,
			Quality: 10000 + v.VerticalRes,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Onet %s не найдены", id)
	}
	return info, nil
}
