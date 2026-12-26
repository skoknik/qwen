// Package dvtv — экстрактор DVTV (Чехия) dvtv.cz / video.aktualne.cz (1-to-1 аналог yt_dlp/extractor/dvtv.py).
package dvtv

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

func (e *Extractor) Name() string { return "dvtv" }

func (e *Extractor) Domains() []string {
	return []string{"dvtv.cz", "www.dvtv.cz", "video.aktualne.cz"}
}

var (
	reDVTVPath = regexp.MustCompile(`/(?:videa|dvtv|rozhovory)/[^/]+`)
	reDVTVCfg  = regexp.MustCompile(`(?s)BBXPlayer\.setup\((\{.*?\})\);`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDVTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("DVTV HTML: %w", err)
	}
	m := reDVTVCfg.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("конфигурация BBXPlayer DVTV не найдена на %s", u)
	}
	return ParseBBXPlayerJSON(m[1], "dvtv", u.String())
}

type dvtvConfig struct {
	ID          string  `json:"mediaid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Tracks      struct {
		HLS []struct {
			Src string `json:"src"`
		} `json:"HLS"`
		MP4 []struct {
			Src   string `json:"src"`
			Label string `json:"label"`
		} `json:"MP4"`
	} `json:"tracks"`
}

// ParseBBXPlayerJSON разбирает JSON BBXPlayer плеера DVTV.
func ParseBBXPlayerJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var cfg dvtvConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON DVTV: %w", err)
	}
	id := cfg.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       cfg.Title,
		Description: cfg.Description,
		Duration:    cfg.Duration,
		Thumbnail:   cfg.Image,
		Uploader:    "DVTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dvtv",
	}
	for i, tr := range cfg.Tracks.HLS {
		if tr.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("hls-%d", i), URL: tr.Src, ManifestURL: tr.Src,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for i, tr := range cfg.Tracks.MP4 {
		if tr.Src == "" {
			continue
		}
		fid := tr.Label
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: tr.Src,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки DVTV %s не найдены", id)
	}
	return info, nil
}
