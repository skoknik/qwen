package youtube

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/youtube/innertube"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

func init() { extractor.Register(&Extractor{}) }

// Extractor реализует извлечение видео и плейлистов с YouTube.
type Extractor struct{}

func (e *Extractor) Name() string { return "youtube" }

func (e *Extractor) Domains() []string {
	return []string{"youtube.com", "youtu.be", "m.youtube.com", "music.youtube.com"}
}

var reID = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/|embed/|live/)([A-Za-z0-9_-]{11})`)

func (e *Extractor) Accept(u *url.URL) bool {
	if strings.Contains(u.Host, "youtu.be") {
		return len(strings.Trim(u.Path, "/")) >= 11
	}
	q := u.Query()
	return q.Get("v") != "" ||
		q.Get("list") != "" ||
		strings.HasPrefix(u.Path, "/shorts/") ||
		strings.HasPrefix(u.Path, "/embed/") ||
		strings.HasPrefix(u.Path, "/live/") ||
		strings.HasPrefix(u.Path, "/playlist") ||
		IsClipURL(u) ||
		IsTabURL(u)
}

// playerResponse — структура ytInitialPlayerResponse и ответа /youtubei/v1/player.
type playerResponse struct {
	VideoDetails struct {
		VideoID          string `json:"videoId"`
		Title            string `json:"title"`
		LengthSeconds    string `json:"lengthSeconds"`
		Author           string `json:"author"`
		ChannelID        string `json:"channelId"`
		ViewCount        string `json:"viewCount"`
		ShortDescription string `json:"shortDescription"`
		IsLiveContent    bool   `json:"isLiveContent"`
		Thumbnail        struct {
			Thumbnails []struct {
				URL string `json:"url"`
			} `json:"thumbnails"`
		} `json:"thumbnail"`
	} `json:"videoDetails"`
	StreamingData struct {
		Formats         []rawFormat `json:"formats"`
		AdaptiveFormats []rawFormat `json:"adaptiveFormats"`
		HLSManifestURL  string      `json:"hlsManifestUrl"`
	} `json:"streamingData"`
	Captions struct {
		PlayerCaptionsTracklistRenderer struct {
			CaptionTracks []struct {
				BaseURL      string `json:"baseUrl"`
				LanguageCode string `json:"languageCode"`
				Kind         string `json:"kind"`
				Name         struct {
					SimpleText string `json:"simpleText"`
				} `json:"name"`
			} `json:"captionTracks"`
		} `json:"playerCaptionsTracklistRenderer"`
	} `json:"captions"`
	Microformat struct {
		PlayerMicroformatRenderer struct {
			PublishDate string `json:"publishDate"`
			Thumbnail   struct {
				URL string `json:"url"`
			} `json:"thumbnail"`
		} `json:"playerMicroformatRenderer"`
	} `json:"microformat"`
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
}

type rawFormat struct {
	Itag            int     `json:"itag"`
	URL             string  `json:"url"`
	SignatureCipher string  `json:"signatureCipher"`
	Cipher          string  `json:"cipher"`
	MimeType        string  `json:"mimeType"`
	Fps             float64 `json:"fps"`
	Quality         string  `json:"quality"`
	Width           int     `json:"width"`
	Height          int     `json:"height"`
	ContentLength   string  `json:"contentLength"`
	AudioSampleRate string  `json:"audioSampleRate"`
	Bitrate         int64   `json:"bitrate"`
	HasVideo        *bool   `json:"hasVideo"`
	HasAudio        *bool   `json:"hasAudio"`
}

type innertubeFetcher struct{ c *utils.Client }

func (f innertubeFetcher) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	return f.c.DoWithHeaders(method, rawURL, body, headers)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if opts == nil {
		opts = &extractor.Options{Client: utils.NewClient()}
	}
	if IsClipURL(u) {
		return e.ExtractClip(ctx, u, opts)
	}
	if IsTabURL(u) {
		return e.ExtractTab(ctx, u, opts)
	}
	listID := u.Query().Get("list")
	id := extractVideoID(u)

	// Плейлист: /playlist?list=... или watch?v=...&list=... (если не задан --no-playlist)
	if listID != "" && (id == "" || !opts.NoPlaylist && strings.HasPrefix(u.Path, "/playlist")) {
		return e.ExtractPlaylist(ctx, listID, opts)
	}
	if id == "" {
		if listID != "" {
			return e.ExtractPlaylist(ctx, listID, opts)
		}
		return nil, fmt.Errorf("не удалось извлечь ID видео из %s", u)
	}

	var preferred []innertube.ClientConfig
	for _, name := range opts.PlayerClients {
		if cc, ok := innertube.ByName(name); ok {
			preferred = append(preferred, cc)
		}
	}

	// Путь 1: InnerTube API с перебором клиентов (ios/android/tv_embedded/web).
	clientUsed, data, itErr := innertube.ExtractBest(innertubeFetcher{opts.Client}, id, preferred...)
	if itErr == nil {
		info, err := ParsePlayerResponse(data)
		if err == nil && hasPlayableURLs(info) {
			info.AdditionalData = map[string]any{"innertube_client": clientUsed.Name}
			return info, nil
		}
		if err != nil && !IsPlayability(err) {
			itErr = err
		}
	}

	// Путь 2: парсинг ytInitialPlayerResponse со страницы watch + расшифровка signatureCipher.
	htmlBytes, err := opts.Client.GetContext(ctx, "https://www.youtube.com/watch?v="+id, map[string]string{
		"Cookie": "CONSENT=YES+1",
	})
	if err != nil {
		if itErr != nil {
			return nil, fmt.Errorf("innertube: %v; страница: %w", itErr, err)
		}
		return nil, err
	}
	watchHTML := string(htmlBytes)

	jsonData, err := utils.ExtractJSONObject(watchHTML, "ytInitialPlayerResponse")
	if err != nil {
		if itErr != nil {
			return nil, fmt.Errorf("innertube: %v; %w", itErr, err)
		}
		return nil, err
	}
	info, err := ParsePlayerResponse(jsonData)
	if err != nil {
		return nil, err
	}

	// Если форматы защищены signatureCipher — загружаем player base.js и расшифровываем в чистом Go.
	if NeedsDecipher(info) {
		if err := decipherFormats(ctx, watchHTML, info, opts.Client); err != nil {
			if !hasPlayableURLs(info) {
				return nil, fmt.Errorf("расшифровка подписи: %w", err)
			}
		}
	}

	// Фильтруем форматы, у которых так и не появился URL.
	playable := info.Formats[:0]
	for _, f := range info.Formats {
		if f.URL != "" {
			playable = append(playable, f)
		}
	}
	info.Formats = playable
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы не найдены для видео %s", id)
	}
	return info, nil
}

func decipherFormats(ctx context.Context, watchHTML string, info *model.VideoInfo, client *utils.Client) error {
	jsURL, err := ExtractPlayerJSURL(watchHTML)
	if err != nil {
		return err
	}
	jsBytes, err := client.GetContext(ctx, jsURL, nil)
	if err != nil {
		return fmt.Errorf("загрузка player JS: %w", err)
	}
	dec, err := ParseDecipherer(string(jsBytes))
	if err != nil {
		return err
	}
	for i := range info.Formats {
		if info.Formats[i].URL == "" && info.Formats[i].SignatureCipher != "" {
			u, err := dec.DecipherCipherURL(info.Formats[i].SignatureCipher)
			if err == nil {
				info.Formats[i].URL = u
			}
		}
	}
	return nil
}

func hasPlayableURLs(info *model.VideoInfo) bool {
	for _, f := range info.Formats {
		if f.URL != "" {
			return true
		}
	}
	return false
}

// IsPlayability — ошибка статуса воспроизводимости (приватное/регион/бот-чек).
func IsPlayability(err error) bool {
	var pe *ErrPlayability
	return errors.As(err, &pe)
}

func extractVideoID(u *url.URL) string {
	if id := u.Query().Get("v"); len(id) == 11 {
		return id
	}
	if m := reID.FindStringSubmatch(u.String()); m != nil {
		return m[1]
	}
	if strings.Contains(u.Host, "youtu.be") {
		p := strings.Trim(u.Path, "/")
		if len(p) >= 11 {
			return p[:11]
		}
	}
	return ""
}

func codecsFromMime(mime string) string {
	if i := strings.Index(mime, `codecs="`); i >= 0 {
		rest := mime[i+8:]
		if j := strings.Index(rest, `"`); j >= 0 {
			return rest[:j]
		}
	}
	return ""
}

func firstCodec(codecs string) string {
	parts := strings.Split(codecs, ",")
	if len(parts) == 0 {
		return "unknown"
	}
	c := strings.TrimSpace(parts[0])
	if strings.HasPrefix(c, "avc") {
		return "h264"
	}
	return c
}

func audioCodec(codecs string) string {
	for _, p := range strings.Split(codecs, ",") {
		c := strings.TrimSpace(p)
		if strings.HasPrefix(c, "mp4a") {
			return "aac"
		}
		if strings.HasPrefix(c, "opus") {
			return "opus"
		}
	}
	return "unknown"
}

func qualityScore(f model.Format) int {
	score := 0
	if f.HasVideo {
		score += 10000 + f.Height
		if f.FPS >= 50 {
			score += 20
		}
	} else {
		score -= 1000
		score += int(f.TBR)
	}
	if f.HasAudio {
		score += 100
	}
	if !f.IsAdaptive {
		score += 50
	}
	switch f.Ext {
	case "mp4", "m4a":
		score += 5
	case "webm":
		score += 3
	}
	return score
}

func formatLabel(f model.Format) string {
	if !f.HasVideo {
		return fmt.Sprintf("audio only (%s %.0fk)", f.ACodec, f.TBR)
	}
	h := strconv.Itoa(f.Height)
	if f.FPS > 0 {
		h += fmt.Sprintf("@%.0f", f.FPS)
	}
	return h + "p " + f.VCodec + "+" + f.ACodec
}
