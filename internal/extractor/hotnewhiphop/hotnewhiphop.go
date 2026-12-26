// Package hotnewhiphop — экстрактор HotNewHipHop hotnewhiphop.com (1-to-1 аналог yt_dlp/extractor/hotnewhiphop.py).
package hotnewhiphop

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

func (e *Extractor) Name() string { return "hotnewhiphop" }

func (e *Extractor) Domains() []string {
	return []string{"hotnewhiphop.com", "www.hotnewhiphop.com"}
}

var (
	reHNHHPath = regexp.MustCompile(`/(?:\d+-|song/|video/)[^/?#]+`)
	reHNHHID   = regexp.MustCompile(`(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHNHHPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reHNHHID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID HotNewHipHop из %s", u)
	}
	apiURL := "https://www.hotnewhiphop.com/ajax/media/getTrack/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("HotNewHipHop API: %w", err)
	}
	return ParseTrackJSON(raw, m[1], u.String())
}

type hnhhTrack struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
	Cover    string  `json:"cover"`
	MediaURL string  `json:"mediaUrl"`
	VideoURL string  `json:"videoUrl"`
}

// ParseTrackJSON разбирает JSON трека HotNewHipHop.
func ParseTrackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var tr hnhhTrack
	if err := json.Unmarshal(data, &tr); err != nil {
		return nil, fmt.Errorf("разбор JSON HotNewHipHop: %w", err)
	}
	id := tr.ID
	if id == "" {
		id = fallbackID
	}
	uploader := tr.Artist
	if uploader == "" {
		uploader = "HotNewHipHop"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      tr.Title,
		Duration:   tr.Duration,
		Thumbnail:  tr.Cover,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "hotnewhiphop",
	}
	if tr.VideoURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "video", URL: tr.VideoURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if tr.MediaURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "audio", URL: tr.MediaURL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 320,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиа HotNewHipHop %s не найдено", id)
	}
	return info, nil
}
