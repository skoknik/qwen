// Package txxx — экстрактор Txxx txxx.com (1-to-1 аналог yt_dlp/extractor/txxx.py).
package txxx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "txxx" }

func (e *Extractor) Domains() []string {
	return []string{"txxx.com", "www.txxx.com", "hclips.com", "upornia.com", "vjav.com", "tubepornclassic.com"}
}

var reTxxxID = regexp.MustCompile(`/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTxxxID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "txxx"
	if m := reTxxxID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://txxx.com/api/videofile.php?video_id=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Txxx: %w", err)
	}
	return ParseVideoFilesJSON(raw, id, u.String())
}

type txxxFile struct {
	VideoURL string `json:"video_url"`
	Format   string `json:"format"`
}

// ParseVideoFilesJSON разбирает JSON-массив источников Txxx API.
func ParseVideoFilesJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var items []txxxFile
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("разбор JSON Txxx: %w", err)
	}
	var formats []model.Format
	for i, it := range items {
		if strings.TrimSpace(it.VideoURL) == "" {
			continue
		}
		ext, proto := "mp4", "https"
		if strings.Contains(it.VideoURL, ".m3u8") {
			ext, proto = "m3u8", "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("txxx-%d", i+1),
			URL:      it.VideoURL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Txxx %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "Txxx " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "txxx",
		Formats:    formats,
	}, nil
}
