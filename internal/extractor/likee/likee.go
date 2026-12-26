// Package likee — экстрактор Likee likee.video (1-to-1 аналог yt_dlp/extractor/likee.py).
package likee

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

func (e *Extractor) Name() string { return "likee" }

func (e *Extractor) Domains() []string {
	return []string{"likee.video", "www.likee.video", "likee.com", "l.likee.video"}
}

var reLikeeID = regexp.MustCompile(`/(?:video|v)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLikeeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLikeeID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Likee из %s", u)
	}
	id := m[1]
	apiURL := "https://api.like-video.com/likee-activity-flow-micro/videoApi/getVideoInfo?postIds=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Likee API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type likeeResp struct {
	Data struct {
		VideoList []struct {
			PostID      string  `json:"postId"`
			Title       string  `json:"title"`
			MsgText     string  `json:"msgText"`
			Nickname    string  `json:"nickname"`
			VideoURL    string  `json:"videoUrl"`
			CoverURL    string  `json:"coverUrl"`
			VideoWidth  int     `json:"videoWidth"`
			VideoHeight int     `json:"videoHeight"`
			LikeCount   int64   `json:"likeCount"`
			PlayCount   int64   `json:"playCount"`
			Duration    float64 `json:"duration"`
		} `json:"videoList"`
	} `json:"data"`
}

// ParseVideoJSON разбирает JSON videoApi/getVideoInfo Likee.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp likeeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Likee: %w", err)
	}
	if len(resp.Data.VideoList) == 0 {
		return nil, fmt.Errorf("видео Likee %s не найдено", fallbackID)
	}
	v := resp.Data.VideoList[0]
	if v.VideoURL == "" {
		return nil, fmt.Errorf("поток Likee %s не найден", fallbackID)
	}
	id := v.PostID
	if id == "" {
		id = fallbackID
	}
	title := v.Title
	if title == "" {
		title = v.MsgText
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Nickname,
		Duration:   v.Duration,
		Thumbnail:  v.CoverURL,
		ViewCount:  v.PlayCount,
		LikeCount:  v.LikeCount,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "likee",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      v.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    v.VideoWidth,
			Height:   v.VideoHeight,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
