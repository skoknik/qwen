// Package dlive — экстрактор DLive dlive.tv (1-to-1 аналог yt_dlp/extractor/dlive.py).
package dlive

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

func (e *Extractor) Name() string { return "dlive" }

func (e *Extractor) Domains() []string {
	return []string{"dlive.tv", "www.dlive.tv"}
}

var (
	reDLiveVOD    = regexp.MustCompile(`^/p/([a-zA-Z0-9+_-]+)`)
	reDLiveStream = regexp.MustCompile(`^/([a-zA-Z0-9_.-]+)$`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDLiveVOD.MatchString(u.Path) || reDLiveStream.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if m := reDLiveVOD.FindStringSubmatch(u.Path); m != nil {
		permlink := m[1]
		apiURL := "https://graphigo.prd.dlive.tv/?permlink=" + url.QueryEscape(permlink)
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("DLive VOD API: %w", err)
		}
		return ParseGraphQLJSON(raw, permlink, u.String())
	}
	if m := reDLiveStream.FindStringSubmatch(u.Path); m != nil {
		user := m[1]
		liveURL := "https://live.prd.dlive.tv/hls/live/" + url.PathEscape(user) + ".m3u8"
		return &model.VideoInfo{
			ID:         user,
			Title:      user + " (DLive)",
			Uploader:   user,
			IsLive:     true,
			URL:        u.String(),
			WebpageURL: u.String(),
			Extractor:  "dlive",
			Formats: []model.Format{{
				ID:       "dlive-live-hls",
				URL:      liveURL,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			}},
		}, nil
	}
	return nil, fmt.Errorf("не удалось разобрать URL DLive %s", u)
}

type dliveResp struct {
	Data struct {
		PastBroadcast struct {
			Permlink     string `json:"permlink"`
			Title        string `json:"title"`
			Length       int    `json:"length"`
			ThumbnailURL string `json:"thumbnailUrl"`
			PlaybackURL  string `json:"playbackUrl"`
			Creator      struct {
				DisplayName string `json:"displayname"`
			} `json:"creator"`
		} `json:"pastBroadcast"`
	} `json:"data"`
}

// ParseGraphQLJSON разбирает JSON DLive GraphQL pastBroadcast.
func ParseGraphQLJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r dliveResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON DLive: %w", err)
	}
	pb := r.Data.PastBroadcast
	if pb.PlaybackURL == "" {
		return nil, fmt.Errorf("поток DLive %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      pb.Title,
		Uploader:   pb.Creator.DisplayName,
		Duration:   float64(pb.Length),
		Thumbnail:  pb.ThumbnailURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "dlive",
		Formats: []model.Format{{
			ID:       "dlive-vod-hls",
			URL:      pb.PlaybackURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
