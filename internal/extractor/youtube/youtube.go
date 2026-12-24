// Package youtube — экстрактор YouTube (MVP фазы 1).
// Извлекает ytInitialPlayerResponse со страницы watch.
package youtube

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "youtube" }

func (e *Extractor) Domains() []string {
	return []string{"youtube.com", "youtu.be", "m.youtube.com", "music.youtube.com"}
}

var reID = regexp.MustCompile(`(?:v=|youtu\.be/|shorts/|embed/)([A-Za-z0-9_-]{11})`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Host == "youtu.be" {
		return len(strings.Trim(u.Path, "/")) == 11
	}
	q := u.Query()
	return q.Get("v") != "" || strings.HasPrefix(u.Path, "/shorts/") || strings.HasPrefix(u.Path, "/embed/")
}

// playerResponse — упрощённая структура ytInitialPlayerResponse.
type playerResponse struct {
	VideoDetails struct {
		VideoID          string `json:"videoId"`
		Title            string `json:"title"`
		LengthSeconds    string `json:"lengthSeconds"`
		Author           string `json:"author"`
		ViewCount        string `json:"viewCount"`
		ShortDescription string `json:"shortDescription"`
	} `json:"videoDetails"`
	StreamingData struct {
		Formats         []rawFormat `json:"formats"`
		AdaptiveFormats []rawFormat `json:"adaptiveFormats"`
	} `json:"streamingData"`
	Microformat struct {
		PlayerMicroformatRenderer struct {
			Thumbnail struct{ URL string } `json:"thumbnail"`
		} `json:"playerMicroformatRenderer"`
	} `json:"microformat"`
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
}

type rawFormat struct {
	Itag          int     `json:"itag"`
	URL           string  `json:"url"`
	MimeType      string  `json:"mimeType"`
	Fps           float64 `json:"fps"`
	Quality       string  `json:"quality"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	ContentLength string  `json:"contentLength"`
	Bitrate       int64   `json:"bitrate"`
	HasVideo      *bool   `json:"hasVideo"`
	HasAudio      *bool   `json:"hasAudio"`
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if id == "" {
		m := reID.FindStringSubmatch(u.String())
		if m == nil {
			return nil, fmt.Errorf("не удалось извлечь ID видео из %s", u)
		}
		id = m[1]
	}
	watchURL := "https://www.youtube.com/watch?v=" + id

	htmlBytes, err := opts.Client.Get(watchURL, map[string]string{
		"Cookie": "CONSENT=YES+1",
	})
	if err != nil {
		return nil, err
	}
	html := string(htmlBytes)

	jsonData, err := utils.ExtractJSONObject(html, "ytInitialPlayerResponse")
	if err != nil {
		return nil, fmt.Errorf("ytInitialPlayerResponse не найден (возможно, изменилась разметка): %w", err)
	}
	var pr playerResponse
	if err := utils.MustUnmarshal(jsonData, &pr); err != nil {
		return nil, err
	}
	if st := pr.PlayabilityStatus.Status; st != "" && st != "OK" {
		return nil, fmt.Errorf("видео недоступно: %s (%s)", st, pr.PlayabilityStatus.Reason)
	}

	info := &model.VideoInfo{
		ID:          pr.VideoDetails.VideoID,
		Title:       pr.VideoDetails.Title,
		URL:         watchURL,
		Extractor:   "youtube",
		Duration:    float64(utils.AtoiDefault(pr.VideoDetails.LengthSeconds, 0)),
		Uploader:    pr.VideoDetails.Author,
		ViewCount:   utils.ParseInt64(pr.VideoDetails.ViewCount),
		Description: pr.VideoDetails.ShortDescription,
		Thumbnail:   pr.Microformat.PlayerMicroformatRenderer.Thumbnail.URL,
	}
	for _, rf := range pr.StreamingData.Formats {
		info.Formats = append(info.Formats, convert(rf, false))
	}
	for _, rf := range pr.StreamingData.AdaptiveFormats {
		info.Formats = append(info.Formats, convert(rf, true))
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы не найдены (требуется расшифровка подписи — фаза 1)")
	}
	return info, nil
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

func extFromMime(mime string) string {
	switch {
	case strings.Contains(mime, "mp4"):
		return "mp4"
	case strings.Contains(mime, "webm"):
		return "webm"
	default:
		return "mp4"
	}
}

func convert(rf rawFormat, adaptive bool) model.Format {
	codecs := codecsFromMime(rf.MimeType)
	isVideo := rf.Height > 0 || strings.HasPrefix(codecs, "av01") || strings.HasPrefix(codecs, "vp") || strings.HasPrefix(codecs, "avc")
	hasAudio := strings.Contains(codecs, "mp4a") || strings.Contains(codecs, "opus") || strings.Contains(codecs, "aac") || !isVideo
	if rf.HasVideo != nil {
		isVideo = *rf.HasVideo
	}
	if rf.HasAudio != nil {
		hasAudio = *rf.HasAudio
	}
	vcodec, acodec := "none", "none"
	if isVideo {
		vcodec = firstCodec(codecs)
	}
	if hasAudio {
		acodec = audioCodec(codecs)
	}
	f := model.Format{
		ID: strconv.Itoa(rf.Itag), URL: rf.URL, Ext: extFromMime(rf.MimeType),
		MIMEType: rf.MimeType, VCodec: vcodec, ACodec: acodec, Protocol: "https",
		Width: rf.Width, Height: rf.Height, FPS: rf.Fps,
		Filesize: utils.ParseInt64(rf.ContentLength), TBR: float64(rf.Bitrate) / 1000,
		HasVideo: isVideo, HasAudio: hasAudio, IsAdaptive: adaptive,
	}
	f.Quality = qualityScore(f)
	f.Label = formatLabel(f)
	return f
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

// qualityScore — упрощённый аналог _get_quality_sort из yt-dlp.
func qualityScore(f model.Format) int {
	score := 0
	if f.HasVideo {
		score += 10000
		score += f.Height
	} else {
		score -= 1000 // аудио отдельно — ниже видео-форматов
	}
	if f.HasAudio {
		score += 100
	}
	if !f.IsAdaptive {
		score += 50 // прогрессивные предпочтительнее для одиночного скачивания
	}
	switch f.Ext {
	case "mp4":
		score += 5
	case "webm":
		score += 3
	}
	return score
}

func formatLabel(f model.Format) string {
	if !f.HasVideo {
		return "audio only (" + f.ACodec + ")"
	}
	h := strconv.Itoa(f.Height)
	if f.FPS > 0 {
		h += fmt.Sprintf("@%.0f", f.FPS)
	}
	return h + "p " + f.VCodec + "+" + f.ACodec
}
