// Package sbs — экстрактор SBS On Demand sbs.com.au (1-to-1 аналог yt_dlp/extractor/sbs.py).
package sbs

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

func (e *Extractor) Name() string { return "sbs" }

func (e *Extractor) Domains() []string {
	return []string{"sbs.com.au", "www.sbs.com.au"}
}

var reSBSID = regexp.MustCompile(`/(?:ondemand/watch|ondemand/video|news/video)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSBSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSBSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SBS из %s", u)
	}
	id := m[1]
	apiURL := "https://www.sbs.com.au/api/video_pdkvars/id/" + id + "?form=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SBS API: %w", err)
	}
	return ParsePDKVars(raw, id, u.String())
}

type sbsPDK struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Duration    int               `json:"duration"`
	Thumbnail   string            `json:"thumbnail"`
	ReleaseURLs map[string]string `json:"releaseUrls"`
}

// ParsePDKVars разбирает JSON sbs.com.au/api/video_pdkvars.
func ParsePDKVars(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p sbsPDK
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON SBS: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Duration:    float64(p.Duration),
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sbs",
	}
	for k, u := range p.ReleaseURLs {
		if u == "" {
			continue
		}
		proto := "https"
		if strings.Contains(u, ".m3u8") || strings.Contains(strings.ToLower(k), "hls") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "sbs-" + k,
			URL:      u,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SBS %s не найдены", id)
	}
	return info, nil
}
