// Package firsttv — экстрактор Первого канала 1tv.ru (1-to-1 аналог yt_dlp/extractor/firsttv.py).
package firsttv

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

func (e *Extractor) Name() string { return "firsttv" }

func (e *Extractor) Domains() []string {
	return []string{"1tv.ru", "1tv.com"}
}

var (
	rePathID   = regexp.MustCompile(`^/[^/]+/[^/]+`)
	rePlaylist = regexp.MustCompile(`data-playlist-url=["']([^"']+)["']`)
	reVideoID  = regexp.MustCompile(`(\d{5,})`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePathID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы 1tv.ru: %w", err)
	}
	playlistURL := ""
	if m := rePlaylist.FindSubmatch(page); m != nil {
		playlistURL = string(m[1])
		if strings.HasPrefix(playlistURL, "//") {
			playlistURL = "https:" + playlistURL
		} else if strings.HasPrefix(playlistURL, "/") {
			playlistURL = "https://www.1tv.ru" + playlistURL
		}
	}
	if playlistURL == "" {
		if m := reVideoID.FindStringSubmatch(u.Path); m != nil {
			playlistURL = "https://www.1tv.ru/playlist?single=true&video_id=" + m[1]
		}
	}
	if playlistURL == "" {
		return nil, fmt.Errorf("не найден playlist URL Первого канала на %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, playlistURL, map[string]string{"Referer": u.String()})
	if err != nil {
		return nil, fmt.Errorf("загрузка плейлиста 1tv.ru: %w", err)
	}
	return ParsePlaylist(raw, u.String())
}

type firstTVItem struct {
	UID     json.RawMessage `json:"uid"`
	Title   string          `json:"title"`
	Poster  string          `json:"poster"`
	Dur     int             `json:"duration"`
	Sources []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
		Res  string `json:"res"`
	} `json:"sources"`
}

// ParsePlaylist разбирает JSON-ответ https://www.1tv.ru/playlist?single=true&...
func ParsePlaylist(data []byte, pageURL string) (*model.VideoInfo, error) {
	var items []firstTVItem
	if err := json.Unmarshal(data, &items); err != nil {
		var single firstTVItem
		if err2 := json.Unmarshal(data, &single); err2 != nil {
			return nil, fmt.Errorf("разбор JSON 1tv.ru: %w", err)
		}
		items = []firstTVItem{single}
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("пустой плейлист 1tv.ru")
	}
	it := items[0]
	id := strings.Trim(string(it.UID), `"`)
	if id == "" {
		id = "1tv"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      it.Title,
		Thumbnail:  it.Poster,
		Duration:   float64(it.Dur),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "firsttv",
	}
	for i, s := range it.Sources {
		if s.Src == "" {
			continue
		}
		src := s.Src
		if strings.HasPrefix(src, "//") {
			src = "https:" + src
		}
		proto := "https"
		ext := "mp4"
		if strings.Contains(src, ".m3u8") || strings.Contains(s.Type, "mpegurl") {
			proto = "m3u8"
		}
		h := parseResHeight(s.Res)
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("1tv-%d", i),
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
			Label:    s.Res,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы 1tv.ru не найдены")
	}
	return info, nil
}

func parseResHeight(s string) int {
	var h int
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			h = h*10 + int(ch-'0')
		} else if h > 0 {
			break
		}
	}
	return h
}
