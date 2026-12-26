// Package mailru — экстрактор Видео Mail.ru (1-to-1 аналог yt_dlp/extractor/mailru.py).
package mailru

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

func (e *Extractor) Name() string { return "mailru" }

func (e *Extractor) Domains() []string {
	return []string{"my.mail.ru", "videoapi.my.mail.ru"}
}

var reMailVideo = regexp.MustCompile(`/(?:mail|bk|inbox|list)/([^/]+)/video/([^/]+)/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMailVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMailVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось распознать URL Видео Mail.ru: %s", u)
	}
	metaURL := fmt.Sprintf("https://my.mail.ru/+/video/meta/%s/%s/%s.json", m[1], m[2], m[3])
	raw, err := opts.Client.GetContext(ctx, metaURL, map[string]string{
		"Referer": u.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка метаданных Mail.ru: %w", err)
	}
	return ParseMeta(raw, m[3], u.String())
}

type mailMeta struct {
	Meta struct {
		ID        string  `json:"id"`
		Title     string  `json:"title"`
		Duration  float64 `json:"duration"`
		Poster    string  `json:"poster"`
		Timestamp int64   `json:"timestamp"`
	} `json:"meta"`
	Author struct {
		Name string `json:"name"`
	} `json:"author"`
	Videos []struct {
		Key string `json:"key"`
		URL string `json:"url"`
	} `json:"videos"`
}

// ParseMeta разбирает JSON /+/video/meta/... от Mail.ru.
func ParseMeta(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var mm mailMeta
	if err := json.Unmarshal(data, &mm); err != nil {
		return nil, fmt.Errorf("разбор JSON Mail.ru: %w", err)
	}
	id := mm.Meta.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      mm.Meta.Title,
		Duration:   mm.Meta.Duration,
		Thumbnail:  fixProto(mm.Meta.Poster),
		Uploader:   mm.Author.Name,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mailru",
	}

	for _, v := range mm.Videos {
		if v.URL == "" {
			continue
		}
		h, _ := strconv.Atoi(strings.TrimSuffix(strings.ToLower(v.Key), "p"))
		info.Formats = append(info.Formats, model.Format{
			ID:       v.Key,
			URL:      fixProto(v.URL),
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h + 100,
			Label:    v.Key,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Mail.ru не найдены")
	}
	return info, nil
}

func fixProto(u string) string {
	if strings.HasPrefix(u, "//") {
		return "https:" + u
	}
	return u
}
