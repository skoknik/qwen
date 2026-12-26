// Package tvp — экстрактор TVP VOD / TVP Stream vod.tvp.pl (1-to-1 аналог yt_dlp/extractor/tvp.py).
package tvp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "tvp" }

func (e *Extractor) Domains() []string {
	return []string{"vod.tvp.pl", "tvp.pl", "tvp.info", "sport.tvp.pl", "stream.tvp.pl"}
}

var reTVPID = regexp.MustCompile(`(?:,|/)(\d{6,})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TVP из %s", u)
	}
	id := m[1]
	apiURL := "https://vod.tvp.pl/api/products/" + id + "/videos/playlist?platform=BROWSER&videoType=MOVIE"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVP VOD API: %w", err)
	}
	return ParsePlaylistJSON(raw, id, u.String())
}

type tvpPlaylist struct {
	Title    string `json:"title"`
	Duration int    `json:"duration"`
	Sources  struct {
		HLS []struct {
			Src string `json:"src"`
		} `json:"HLS"`
		DASH []struct {
			Src string `json:"src"`
		} `json:"DASH"`
		MP4 []struct {
			Src string `json:"src"`
		} `json:"MP4"`
	} `json:"sources"`
}

// ParsePlaylistJSON разбирает JSON-плейлист TVP VOD API.
func ParsePlaylistJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p tvpPlaylist
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON TVP: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Title,
		Duration:   float64(p.Duration),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tvp",
	}
	for i, s := range p.Sources.HLS {
		if s.Src != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("tvp-hls-%d", i),
				URL:      s.Src,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
	}
	for i, s := range p.Sources.DASH {
		if s.Src != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("tvp-dash-%d", i),
				URL:      s.Src,
				Ext:      "mp4",
				Protocol: "dash",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	for i, s := range p.Sources.MP4 {
		if s.Src != "" {
			proto := "https"
			if strings.Contains(s.Src, ".m3u8") {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("tvp-mp4-%d", i),
				URL:      s.Src,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVP %s не найдены", id)
	}
	return info, nil
}
