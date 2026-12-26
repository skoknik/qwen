// Package qqmusic — экстрактор QQ Music y.qq.com (1-to-1 аналог yt_dlp/extractor/qqmusic.py).
package qqmusic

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

func (e *Extractor) Name() string { return "qqmusic" }

func (e *Extractor) Domains() []string {
	return []string{"y.qq.com", "i.y.qq.com"}
}

var reQQSongMID = regexp.MustCompile(`/songDetail/([A-Za-z0-9]+)|/song/([A-Za-z0-9]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reQQSongMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	mid := ""
	if m := reQQSongMID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			mid = m[1]
		} else {
			mid = m[2]
		}
	}
	if mid == "" {
		return nil, fmt.Errorf("не удалось извлечь songmid QQMusic из %s", u)
	}
	apiURL := "https://c.y.qq.com/v8/fcg-bin/fcg_play_single_song.fcg?songmid=" + url.QueryEscape(mid) + "&format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://y.qq.com/"})
	if err != nil {
		return nil, fmt.Errorf("QQMusic API: %w", err)
	}
	return ParseSongJSON(raw, mid, u.String())
}

type qqSongResp struct {
	Data []struct {
		MID      string `json:"mid"`
		Title    string `json:"title"`
		Interval int    `json:"interval"`
		Album    struct {
			Name string `json:"name"`
		} `json:"album"`
		Singer []struct {
			Name string `json:"name"`
		} `json:"singer"`
	} `json:"data"`
	URL map[string]string `json:"url"`
}

// ParseSongJSON разбирает JSON c.y.qq.com/v8/fcg-bin/fcg_play_single_song.fcg.
func ParseSongJSON(data []byte, mid, pageURL string) (*model.VideoInfo, error) {
	var r qqSongResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON QQMusic: %w", err)
	}
	if len(r.Data) == 0 {
		return nil, fmt.Errorf("трек QQMusic %s не найден", mid)
	}
	s := r.Data[0]
	artist := ""
	if len(s.Singer) > 0 {
		artist = s.Singer[0].Name
	}
	info := &model.VideoInfo{
		ID:         mid,
		Title:      s.Title,
		Uploader:   artist,
		Artist:     artist,
		Track:      s.Title,
		Album:      s.Album.Name,
		Duration:   float64(s.Interval),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "qqmusic",
	}
	for k, u := range r.URL {
		if u == "" {
			continue
		}
		if len(u) > 4 && u[:4] != "http" {
			u = "https://" + u
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "qq-" + k,
			URL:      u,
			Ext:      "m4a",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки QQMusic %s не найдены", mid)
	}
	return info, nil
}
