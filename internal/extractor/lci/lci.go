// Package lci — экстрактор LCI / TF1 Info (1-to-1 аналог yt_dlp/extractor/lci.py).
package lci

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

func (e *Extractor) Name() string { return "lci" }

func (e *Extractor) Domains() []string {
	return []string{"lci.fr", "www.lci.fr", "tf1info.fr", "www.tf1info.fr"}
}

var reLCIID = regexp.MustCompile(`-(\d{6,})\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLCIID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLCIID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID LCI из %s", u)
	}
	id := m[1]
	apiURL := "https://mediainfo.tf1.fr/mediainfocombo/" + id + "?context=MYTF1&pver=4001000"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("LCI API: %w", err)
	}
	return ParseMediaInfoJSON(raw, id, u.String())
}

type lciResp struct {
	Delivery struct {
		URL    string `json:"url"`
		Format string `json:"format"`
	} `json:"delivery"`
	Media struct {
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
	} `json:"media"`
}

// ParseMediaInfoJSON разбирает JSON mediainfocombo LCI/TF1 Info.
func ParseMediaInfoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp lciResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON LCI: %w", err)
	}
	if resp.Delivery.URL == "" {
		return nil, fmt.Errorf("поток LCI %s не найден", id)
	}
	proto := "m3u8"
	if resp.Delivery.Format == "dash" {
		proto = "dash"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      resp.Media.Title,
		Duration:   resp.Media.Duration,
		Uploader:   "LCI / TF1 Info",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "lci",
		Formats: []model.Format{{
			ID:       proto,
			URL:      resp.Delivery.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
