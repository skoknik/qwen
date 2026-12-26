// Package twitter — экстрактор Twitter / X (1-to-1 аналог yt_dlp/extractor/twitter.py).
package twitter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "twitter" }

func (e *Extractor) Domains() []string {
	return []string{"twitter.com", "x.com", "mobile.twitter.com", "fxtwitter.com", "vxtwitter.com"}
}

var reStatusID = regexp.MustCompile(`/status(?:es)?/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStatusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reStatusID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID твита из %s", u)
	}
	id := m[1]
	// Публичный syndication endpoint X/Twitter (не требует OAuth).
	apiURL := "https://cdn.syndication.twimg.com/tweet-result?id=" + id + "&lang=en&token=a"
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{
		"Referer": "https://platform.twitter.com/",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка твита %s: %w", id, err)
	}
	return ParseSyndication(raw, id)
}

type syndicationTweet struct {
	IDStr string `json:"id_str"`
	Text  string `json:"text"`
	User  struct {
		Name       string `json:"name"`
		ScreenName string `json:"screen_name"`
	} `json:"user"`
	MediaDetails []struct {
		Type          string `json:"type"`
		MediaURLHttps string `json:"media_url_https"`
		VideoInfo     struct {
			DurationMillis int64 `json:"duration_millis"`
			Variants       []struct {
				Bitrate     int64  `json:"bitrate"`
				ContentType string `json:"content_type"`
				URL         string `json:"url"`
			} `json:"variants"`
		} `json:"video_info"`
	} `json:"mediaDetails"`
}

// ParseSyndication разбирает JSON ответа cdn.syndication.twimg.com/tweet-result.
func ParseSyndication(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var tw syndicationTweet
	if err := json.Unmarshal(data, &tw); err != nil {
		return nil, fmt.Errorf("разбор JSON Twitter: %w", err)
	}
	id := tw.IDStr
	if id == "" {
		id = fallbackID
	}
	title := strings.TrimSpace(tw.Text)
	if title == "" {
		title = "Tweet " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   tw.User.Name,
		UploaderID: tw.User.ScreenName,
		URL:        "https://x.com/i/status/" + id,
		WebpageURL: "https://x.com/i/status/" + id,
		Extractor:  "twitter",
	}

	for _, md := range tw.MediaDetails {
		if md.MediaURLHttps != "" && info.Thumbnail == "" {
			info.Thumbnail = md.MediaURLHttps
		}
		if md.VideoInfo.DurationMillis > 0 && info.Duration == 0 {
			info.Duration = float64(md.VideoInfo.DurationMillis) / 1000.0
		}
		for i, v := range md.VideoInfo.Variants {
			if v.URL == "" {
				continue
			}
			isHLS := strings.Contains(v.ContentType, "mpegurl") || strings.Contains(v.URL, ".m3u8")
			ext := "mp4"
			proto := "https"
			fid := "http-" + strconv.FormatInt(v.Bitrate/1000, 10)
			if isHLS {
				proto = "m3u8"
				fid = fmt.Sprintf("hls-%d", i)
			}
			w, h := parseTwitterResolution(v.URL)
			info.Formats = append(info.Formats, model.Format{
				ID:       fid,
				URL:      v.URL,
				Ext:      ext,
				MIMEType: v.ContentType,
				Protocol: proto,
				Width:    w,
				Height:   h,
				TBR:      float64(v.Bitrate) / 1000.0,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + h + int(v.Bitrate/100000),
				Label:    fid,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео в твите %s не найдено", id)
	}
	return info, nil
}

var reTwitterRes = regexp.MustCompile(`/(\d{2,4})x(\d{2,4})/`)

func parseTwitterResolution(rawURL string) (int, int) {
	m := reTwitterRes.FindStringSubmatch(rawURL)
	if m == nil {
		return 0, 0
	}
	w, _ := strconv.Atoi(m[1])
	h, _ := strconv.Atoi(m[2])
	return w, h
}
