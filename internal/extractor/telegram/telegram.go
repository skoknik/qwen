// Package telegram — экстрактор Telegram Embed t.me (1-to-1 аналог yt_dlp/extractor/telegram.py).
package telegram

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "telegram" }

func (e *Extractor) Domains() []string {
	return []string{"t.me", "telegram.me", "telegram.dog"}
}

var (
	reTGPost    = regexp.MustCompile(`^/(?:s/)?([a-zA-Z0-9_]{3,})/(\d+)`)
	reVideoSrc  = regexp.MustCompile(`<video[^>]+src=["']([^"']+)["']`)
	reSourceSrc = regexp.MustCompile(`<source[^>]+src=["']([^"']+)["']`)
	reMsgText   = regexp.MustCompile(`(?s)<div[^>]+class="[^"]*tgme_widget_message_text[^"]*"[^>]*>(.*?)</div>`)
	reThumb     = regexp.MustCompile(`background-image:url\(['"]?(https?://[^'")]+)['"]?\)`)
	reTags      = regexp.MustCompile(`<[^>]+>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTGPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTGPost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь канал/пост Telegram из %s", u)
	}
	channel, msgID := m[1], m[2]
	embedURL := fmt.Sprintf("https://t.me/%s/%s?embed=1&single=1", channel, msgID)
	page, err := opts.Client.GetContext(ctx, embedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Telegram embed: %w", err)
	}
	return ParseEmbedHTML(page, channel, msgID, u.String())
}

// ParseEmbedHTML извлекает видео и описание из HTML-виджета t.me/<channel>/<id>?embed=1.
func ParseEmbedHTML(page []byte, channel, msgID, pageURL string) (*model.VideoInfo, error) {
	videoURL := ""
	if m := reVideoSrc.FindSubmatch(page); m != nil {
		videoURL = html.UnescapeString(string(m[1]))
	} else if m := reSourceSrc.FindSubmatch(page); m != nil {
		videoURL = html.UnescapeString(string(m[1]))
	}
	if videoURL == "" {
		return nil, fmt.Errorf("видео в посте Telegram %s/%s не найдено", channel, msgID)
	}
	title := fmt.Sprintf("%s #%s", channel, msgID)
	desc := ""
	if m := reMsgText.FindSubmatch(page); m != nil {
		clean := strings.TrimSpace(html.UnescapeString(reTags.ReplaceAllString(string(m[1]), " ")))
		if clean != "" {
			desc = clean
			runes := []rune(clean)
			if len(runes) > 80 {
				title = string(runes[:80])
			} else {
				title = clean
			}
		}
	}
	thumb := ""
	if m := reThumb.FindSubmatch(page); m != nil {
		thumb = html.UnescapeString(string(m[1]))
	}
	return &model.VideoInfo{
		ID:          channel + "-" + msgID,
		Title:       title,
		Description: desc,
		Uploader:    channel,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telegram",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      videoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
