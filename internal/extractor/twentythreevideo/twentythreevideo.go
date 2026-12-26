// Package twentythreevideo — экстрактор TwentyThree Video twentythree.com (1-to-1 аналог yt_dlp/extractor/twentythreevideo.py).
package twentythreevideo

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

func (e *Extractor) Name() string { return "twentythreevideo" }

func (e *Extractor) Domains() []string {
	return []string{"twentythree.com", "video.twentythree.net"}
}

var re23VideoID = regexp.MustCompile(`/manage/video/(\d+)|/v\.ihtml/player\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re23VideoID.MatchString(u.Path) || u.Query().Get("photo_id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("photo_id")
	if id == "" {
		id = "twentythree"
		if m := re23VideoID.FindStringSubmatch(u.Path); m != nil && m[1] != "" {
			id = m[1]
		}
	}
	apiURL := fmt.Sprintf("https://%s/api/photo/list?format=json&photo_id=%s", u.Host, url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TwentyThree: %w", err)
	}
	return ParsePhotoJSON(raw, id, u.String())
}

type ttPhotoResp struct {
	Photo struct {
		Title       string  `json:"title"`
		Description string  `json:"content_text"`
		Duration    float64 `json:"video_length"`
		HDDownload  string  `json:"video_hd_download"`
		HLSStream   string  `json:"video_hls_download"`
	} `json:"photo"`
}

// ParsePhotoJSON разбирает JSON-метаданные TwentyThree Video.
func ParsePhotoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r ttPhotoResp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON TwentyThree: %w", err)
	}
	var formats []model.Format
	if r.Photo.HLSStream != "" {
		formats = append(formats, model.Format{
			ID:       "23-hls",
			URL:      r.Photo.HLSStream,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if r.Photo.HDDownload != "" {
		formats = append(formats, model.Format{
			ID:       "23-hd",
			URL:      r.Photo.HDDownload,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TwentyThree %s не найдены", id)
	}
	title := r.Photo.Title
	if title == "" {
		title = "TwentyThree " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: r.Photo.Description,
		Duration:    r.Photo.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "twentythreevideo",
		Formats:     formats,
	}, nil
}
