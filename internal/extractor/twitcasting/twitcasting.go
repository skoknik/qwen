// Package twitcasting — экстрактор TwitCasting twitcasting.tv (1-to-1 аналог yt_dlp/extractor/twitcasting.py).
package twitcasting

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

func (e *Extractor) Name() string { return "twitcasting" }

func (e *Extractor) Domains() []string {
	return []string{"twitcasting.tv", "www.twitcasting.tv"}
}

var reTwitCastingMovie = regexp.MustCompile(`^/([^/]+)/movie/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTwitCastingMovie.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTwitCastingMovie.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TwitCasting из %s", u)
	}
	uploader, id := m[1], m[2]
	apiURL := "https://twitcasting.tv/streamserver.php?target=" + url.QueryEscape(uploader) + "&mode=client&player=pc_web"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TwitCasting API: %w", err)
	}
	return ParseStreamServer(raw, id, uploader, u.String())
}

type tcStreamServer struct {
	Movie struct {
		ID   int  `json:"id"`
		Live bool `json:"live"`
	} `json:"movie"`
	HLS struct {
		Host string `json:"host"`
		Proto string `json:"proto"`
		Source bool `json:"source"`
	} `json:"hls"`
	TCStream struct {
		Streams map[string]string `json:"streams"`
	} `json:"tc-hls"`
}

// ParseStreamServer разбирает JSON streamserver.php TwitCasting.
func ParseStreamServer(data []byte, id, uploader, pageURL string) (*model.VideoInfo, error) {
	var s tcStreamServer
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON TwitCasting: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      uploader + " #" + id,
		Uploader:   uploader,
		IsLive:     s.Movie.Live,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "twitcasting",
	}
	for k, u := range s.TCStream.Streams {
		if u == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "tc-" + k,
			URL:      u,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 && s.HLS.Host != "" {
		proto := s.HLS.Proto
		if proto == "" {
			proto = "https"
		}
		hlsURL := fmt.Sprintf("%s://%s/tc.edge/v1/streams/%s/fmp4/stream.m3u8", proto, s.HLS.Host, id)
		info.Formats = append(info.Formats, model.Format{
			ID:       "tc-hls",
			URL:      hlsURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TwitCasting %s не найдены", id)
	}
	return info, nil
}
