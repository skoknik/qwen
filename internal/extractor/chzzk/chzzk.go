// Package chzzk — экстрактор Naver CHZZK chzzk.naver.com (1-to-1 аналог yt_dlp/extractor/chzzk.py).
package chzzk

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

func (e *Extractor) Name() string { return "chzzk" }

func (e *Extractor) Domains() []string {
	return []string{"chzzk.naver.com"}
}

var (
	reChzzkLive  = regexp.MustCompile(`/live/([a-f0-9]{32})`)
	reChzzkVideo = regexp.MustCompile(`/video/(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reChzzkLive.MatchString(u.Path) || reChzzkVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if m := reChzzkLive.FindStringSubmatch(u.Path); m != nil {
		cid := m[1]
		apiURL := "https://api.chzzk.naver.com/service/v2/channels/" + cid + "/live-detail"
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("CHZZK Live API: %w", err)
		}
		return ParseLiveDetail(raw, cid, u.String())
	}
	if m := reChzzkVideo.FindStringSubmatch(u.Path); m != nil {
		vid := m[1]
		apiURL := "https://api.chzzk.naver.com/service/v2/videos/" + vid
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("CHZZK Video API: %w", err)
		}
		return ParseVideoDetail(raw, vid, u.String())
	}
	return nil, fmt.Errorf("не удалось распознать URL CHZZK: %s", u)
}

type chzzkLiveResp struct {
	Content struct {
		LiveID           int    `json:"liveId"`
		LiveTitle        string `json:"liveTitle"`
		LivePlaybackJSON string `json:"livePlaybackJson"`
		Channel          struct {
			ChannelName string `json:"channelName"`
		} `json:"channel"`
	} `json:"content"`
}

type chzzkPlayback struct {
	Media []struct {
		MediaID  string `json:"mediaId"`
		Protocol string `json:"protocol"`
		Path     string `json:"path"`
	} `json:"media"`
}

// ParseLiveDetail разбирает JSON-ответ api.chzzk.naver.com/service/v2/channels/<id>/live-detail.
func ParseLiveDetail(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r chzzkLiveResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON CHZZK Live: %w", err)
	}
	var pb chzzkPlayback
	if err := json.Unmarshal([]byte(r.Content.LivePlaybackJSON), &pb); err != nil {
		return nil, fmt.Errorf("разбор livePlaybackJson CHZZK: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      r.Content.LiveTitle,
		Uploader:   r.Content.Channel.ChannelName,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "chzzk",
	}
	for _, m := range pb.Media {
		if m.Path == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       m.MediaID,
			URL:      m.Path,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CHZZK Live %s не найдены", fallbackID)
	}
	return info, nil
}

type chzzkVideoResp struct {
	Content struct {
		VideoNo      int    `json:"videoNo"`
		VideoTitle   string `json:"videoTitle"`
		Duration     int    `json:"duration"`
		ThumbnailURL string `json:"thumbnailImageUrl"`
		VodURL       string `json:"vodUrl"`
		Channel      struct {
			ChannelName string `json:"channelName"`
		} `json:"channel"`
	} `json:"content"`
}

// ParseVideoDetail разбирает JSON-ответ api.chzzk.naver.com/service/v2/videos/<id>.
func ParseVideoDetail(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r chzzkVideoResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON CHZZK Video: %w", err)
	}
	if r.Content.VodURL == "" {
		return nil, fmt.Errorf("поток CHZZK VOD %s не найден", fallbackID)
	}
	return &model.VideoInfo{
		ID:         fallbackID,
		Title:      r.Content.VideoTitle,
		Uploader:   r.Content.Channel.ChannelName,
		Duration:   float64(r.Content.Duration),
		Thumbnail:  r.Content.ThumbnailURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "chzzk",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      r.Content.VodURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
