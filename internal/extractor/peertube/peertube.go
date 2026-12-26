// Package peertube — экстрактор PeerTube (1-to-1 аналог yt_dlp/extractor/peertube/peertube.py).
package peertube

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

func (e *Extractor) Name() string { return "peertube" }

func (e *Extractor) Domains() []string {
	return []string{"framatube.org", "peertube.tv", "tilvids.com", "tube.tchncs.de", "diode.zone"}
}

var reVideoID = regexp.MustCompile(`^/(?:w|videos/watch|videos/embed)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео PeerTube из %s", u)
	}
	id := m[1]
	apiURL := fmt.Sprintf("%s://%s/api/v1/videos/%s", u.Scheme, u.Host, id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("PeerTube API %s: %w", apiURL, err)
	}
	return ParseVideo(raw, u.Scheme+"://"+u.Host, u.String())
}

type ptVideo struct {
	UUID          string  `json:"uuid"`
	ShortUUID     string  `json:"shortUUID"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Duration      float64 `json:"duration"`
	Views         int64   `json:"views"`
	Likes         int64   `json:"likes"`
	ThumbnailPath string  `json:"thumbnailPath"`
	Channel       struct {
		DisplayName string `json:"displayName"`
	} `json:"channel"`
	Files []struct {
		FileURL    string `json:"fileUrl"`
		Size       int64  `json:"size"`
		FPS        float64 `json:"fps"`
		Resolution struct {
			ID    int    `json:"id"`
			Label string `json:"label"`
		} `json:"resolution"`
	} `json:"files"`
	StreamingPlaylists []struct {
		PlaylistURL string `json:"playlistUrl"`
	} `json:"streamingPlaylists"`
}

// ParseVideo разбирает JSON ответа /api/v1/videos/{id} любого инстанса PeerTube.
func ParseVideo(data []byte, baseOrigin, pageURL string) (*model.VideoInfo, error) {
	var v ptVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON PeerTube: %w", err)
	}
	id := v.ShortUUID
	if id == "" {
		id = v.UUID
	}
	thumb := v.ThumbnailPath
	if thumb != "" && baseOrigin != "" && thumb[0] == '/' {
		thumb = baseOrigin + thumb
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Name,
		Description: v.Description,
		Duration:    v.Duration,
		ViewCount:   v.Views,
		LikeCount:   v.Likes,
		Uploader:    v.Channel.DisplayName,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "peertube",
	}

	for _, f := range v.Files {
		if f.FileURL == "" {
			continue
		}
		h := f.Resolution.ID
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%dp", h),
			URL:      f.FileURL,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   h,
			FPS:      f.FPS,
			Filesize: f.Size,
			HasVideo: h > 0,
			HasAudio: true,
			Quality:  10000 + h + 100,
			Label:    f.Resolution.Label,
		})
	}
	for i, sp := range v.StreamingPlaylists {
		if sp.PlaylistURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:          fmt.Sprintf("hls-%d", i),
			URL:         sp.PlaylistURL,
			ManifestURL: sp.PlaylistURL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10500,
			Label:       "HLS",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы PeerTube не найдены")
	}
	return info, nil
}
