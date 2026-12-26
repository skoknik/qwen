// Package drbonanza — экстрактор DR Bonanza (архив DR, Дания) dr.dk/bonanza (1-to-1 аналог yt_dlp/extractor/drbonanza.py).
package drbonanza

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

func (e *Extractor) Name() string { return "drbonanza" }

func (e *Extractor) Domains() []string {
	return []string{"dr.dk", "www.dr.dk"}
}

var reDRBonanzaPath = regexp.MustCompile(`/bonanza/serie/\d+/[^/]+/(\d+)/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDRBonanzaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "drbonanza"
	if m := reDRBonanzaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DRBonanza: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reBonanzaData = regexp.MustCompile(`(?s)data-asset='(\{.*?\})'`)

type bonanzaAsset struct {
	AssetTitle  string  `json:"AssetTitle"`
	Description string  `json:"Description"`
	Duration    float64 `json:"Duration"`
	Image       string  `json:"Image"`
	Files       []struct {
		Location string `json:"Location"`
		Type     string `json:"Type"`
	} `json:"Files"`
}

// ParsePageHTML разбирает data-asset архивного выпуска DR Bonanza.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reBonanzaData.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные DR Bonanza %s не найдены", id)
	}
	var a bonanzaAsset
	if err := json.Unmarshal([]byte(m[1]), &a); err != nil {
		return nil, fmt.Errorf("разбор JSON DR Bonanza: %w", err)
	}
	var formats []model.Format
	for i, f := range a.Files {
		if f.Location == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("bonanza-%d", i),
			URL:      f.Location,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("файлы DR Bonanza %s не найдены", id)
	}
	title := a.AssetTitle
	if title == "" {
		title = "DR Bonanza " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "drbonanza",
		Formats:     formats,
	}, nil
}
