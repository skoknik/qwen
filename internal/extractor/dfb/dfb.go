// Package dfb — экстрактор DFB-TV (Немецкий футбольный союз) tv.dfb.de (1-to-1 аналог yt_dlp/extractor/dfb.py).
package dfb

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "dfb" }

func (e *Extractor) Domains() []string {
	return []string{"tv.dfb.de", "dfb.de", "www.dfb.de"}
}

var reDFBID = regexp.MustCompile(`/video/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDFBID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDFBID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID DFB-TV из %s", u)
	}
	apiURL := "https://tv.dfb.de/server/hd_video.php?play=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("DFB-TV API: %w", err)
	}
	return ParseVideoXML(raw, m[1], u.String())
}

type dfbXML struct {
	Video struct {
		ID       string  `xml:"id"`
		Title    string  `xml:"title"`
		Duration float64 `xml:"duration"`
		Image    string  `xml:"image"`
		URL      string  `xml:"url"`
	} `xml:"video"`
}

// ParseVideoXML разбирает XML ответ tv.dfb.de/server/hd_video.php.
func ParseVideoXML(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var doc dfbXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML DFB-TV: %w", err)
	}
	v := doc.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Image,
		Uploader:   "DFB-TV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "dfb",
	}
	if v.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.URL, ManifestURL: v.URL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток DFB-TV %s не найден", id)
	}
	return info, nil
}
