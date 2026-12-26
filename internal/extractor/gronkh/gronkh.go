// Package gronkh — экстрактор Gronkh.tv (Германия) gronkh.tv (1-to-1 аналог yt_dlp/extractor/gronkh.py).
package gronkh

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

func (e *Extractor) Name() string { return "gronkh" }

func (e *Extractor) Domains() []string {
	return []string{"gronkh.tv", "www.gronkh.tv"}
}

var reGronkhID = regexp.MustCompile(`/streams/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGronkhID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGronkhID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Gronkh.tv из %s", u)
	}
	apiURL := "https://api.gronkh.tv/v1/video/info?episode=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Gronkh.tv API: %w", err)
	}
	return ParseVideoInfoJSON(raw, m[1], u.String())
}

type gronkhVideo struct {
	Episode     int     `json:"episode"`
	Title       string  `json:"title"`
	VideoLength float64 `json:"video_length"`
	PreviewURL  string  `json:"preview_url"`
	PlaylistURL string  `json:"playlist_url"`
}

// ParseVideoInfoJSON разбирает JSON api.gronkh.tv/v1/video/info.
func ParseVideoInfoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v gronkhVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Gronkh.tv: %w", err)
	}
	id := fallbackID
	if v.Episode > 0 {
		id = fmt.Sprintf("%d", v.Episode)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.VideoLength,
		Thumbnail:  v.PreviewURL,
		Uploader:   "Gronkh",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gronkh",
	}
	if v.PlaylistURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.PlaylistURL, ManifestURL: v.PlaylistURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("поток Gronkh.tv %s не найден", id)
	}
	return info, nil
}
