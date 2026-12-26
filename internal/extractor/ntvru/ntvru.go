// Package ntvru — экстрактор НТВ ntv.ru (1-to-1 аналог yt_dlp/extractor/ntvru.py).
package ntvru

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "ntvru" }

func (e *Extractor) Domains() []string {
	return []string{"ntv.ru"}
}

var (
	reNTVPath = regexp.MustCompile(`/(?:video|novosti|peredacha|serial)/[^/]+`)
	reVideoID = regexp.MustCompile(`video_id\s*[:=]\s*["']?(\d+)`)
	reMetaID  = regexp.MustCompile(`ntv\.ru/vi(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы ntv.ru: %w", err)
	}
	var vid string
	if m := reVideoID.FindSubmatch(page); m != nil {
		vid = string(m[1])
	} else if m := reMetaID.FindSubmatch(page); m != nil {
		vid = string(m[1])
	}
	if vid == "" {
		return nil, fmt.Errorf("не найден video_id НТВ на %s", u)
	}
	xmlURL := "https://www.ntv.ru/vi" + vid + "/"
	raw, err := opts.Client.GetContext(ctx, xmlURL, map[string]string{"Referer": u.String()})
	if err != nil {
		return nil, fmt.Errorf("загрузка XML НТВ %s: %w", vid, err)
	}
	return ParseVideoXML(raw, vid, u.String())
}

type ntvXML struct {
	Data struct {
		Title       string `xml:"title"`
		Description string `xml:"description"`
		Video       struct {
			ID         string `xml:"id"`
			Preview    string `xml:"preview"`
			TotalTime  int    `xml:"totaltime"`
			File       string `xml:"file"`
			HiFile     string `xml:"hi_file"`
			WebmFile   string `xml:"webm_file"`
			HLS        string `xml:"hls"`
			MediaHost  string `xml:"media_host"`
		} `xml:"video"`
	} `xml:"data"`
}

// ParseVideoXML разбирает XML-манифест плеера НТВ (/vi<id>/).
func ParseVideoXML(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var doc ntvXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML ntv.ru: %w", err)
	}
	v := doc.Data.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	host := strings.TrimRight(v.MediaHost, "/")
	if host == "" {
		host = "https://media2.ntv.ru"
	} else if !strings.HasPrefix(host, "http") {
		host = "https://" + host
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       strings.TrimSpace(doc.Data.Title),
		Description: strings.TrimSpace(doc.Data.Description),
		Thumbnail:   v.Preview,
		Duration:    float64(v.TotalTime),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ntvru",
	}
	add := func(fid, raw, ext, proto string, h int) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if !strings.HasPrefix(raw, "http") {
			raw = host + "/" + strings.TrimLeft(raw, "/")
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      raw,
			Ext:      ext,
			Protocol: proto,
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
		})
	}
	add("hls", v.HLS, "mp4", "m3u8", 720)
	add("hi", v.HiFile, "mp4", "https", 720)
	add("mp4", v.File, "mp4", "https", 480)
	add("webm", v.WebmFile, "webm", "https", 480)

	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки НТВ %s не найдены", id)
	}
	return info, nil
}
