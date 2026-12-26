// Package videopress — экстрактор WordPress VideoPress videopress.com (1-to-1 аналог yt_dlp/extractor/videopress.py).
package videopress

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

func (e *Extractor) Name() string { return "videopress" }

func (e *Extractor) Domains() []string {
	return []string{"videopress.com", "www.videopress.com", "video.wordpress.com"}
}

var reVideoPressID = regexp.MustCompile(`/(?:v|embed)/([a-zA-Z0-9]{8})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoPressID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoPressID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь GUID VideoPress из %s", u)
	}
	apiURL := "https://public-api.wordpress.com/rest/v1.1/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("VideoPress API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type vpVideo struct {
	GUID        string  `json:"guid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Original    string  `json:"original"`
	FileURLBase struct {
		HTTPS string `json:"https"`
	} `json:"file_url_base"`
	Files map[string]struct {
		MP4 string `json:"mp4"`
		HLS string `json:"hls"`
	} `json:"files"`
}

// ParseVideoJSON разбирает JSON public-api.wordpress.com/rest/v1.1/videos/.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v vpVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON VideoPress: %w", err)
	}
	id := v.GUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.DurationMS / 1000.0,
		Thumbnail:   v.Poster,
		Uploader:    "VideoPress",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "videopress",
	}
	base := v.FileURLBase.HTTPS
	for label, f := range v.Files {
		if f.HLS != "" {
			u := base + f.HLS
			info.Formats = append(info.Formats, model.Format{
				ID: label + "-hls", URL: u, ManifestURL: u,
				Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
			})
		}
		if f.MP4 != "" {
			u := base + f.MP4
			info.Formats = append(info.Formats, model.Format{
				ID: label + "-mp4", URL: u,
				Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
			})
		}
	}
	if v.Original != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "original", URL: v.Original,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10900,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VideoPress %s не найдены", id)
	}
	return info, nil
}
