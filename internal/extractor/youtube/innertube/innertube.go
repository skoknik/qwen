// Package innertube — клиент InnerTube API YouTube (аналог внутренностей
// YoutubeIE из yt-dlp): POST на /youtubei/v1/player с перебором клиентов.
package innertube

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// ClientConfig — описание клиента (константы публичного плеера, как в yt-dlp/_innertube.py).
type ClientConfig struct {
	Name      string
	Key       string
	Version   string
	UserAgent string
}

var (
	Web = ClientConfig{
		Name: "web", Version: "2.20240101.00.00",
		Key:       "AIzaSyAO_FJ2SlqU8Q4STEHLGCilw_Y9_11qcW8",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36",
	}
	Android = ClientConfig{
		Name: "android", Version: "19.09.37",
		Key:       "AIzaSyA8eiZmM1FaDVjRy-df2KTyQ_vz_yYM39w",
		UserAgent: "com.google.android.youtube/19.09.37 (Linux; U; Android 11) gzip",
	}
	IOS = ClientConfig{
		Name: "ios", Version: "19.09.3",
		Key:       "AIzaSyOB8dxIDNNxSIjIigXIKXObCkF9QaSGoBE",
		UserAgent: "com.google.ios.youtube/19.09.3 (iPhone14,3; U; CPU iOS 15_6 like Mac OS X)",
	}
	TVEmbedded = ClientConfig{
		Name: "tv_embedded", Version: "2.9",
		Key:       "AIzaSyBFw0Qbyq9zTFTd-tUY6dZWTgaQzuU17R8",
		UserAgent: "Mozilla/5.0 (ChromiumStylePlatform) Cobalt/Version",
	}
)

// Clients — порядок перебора при фолбэке (аналог preferred_clients).
var Clients = []ClientConfig{Android, IOS, TVEmbedded, Web}

// Fetcher выполняет HTTP-запросы с кастомными заголовками (интерфейс для тестов).
type Fetcher interface {
	DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error)
}

// BuildPlayerBody строит JSON-тело запроса к /player.
func BuildPlayerBody(videoID string, c ClientConfig) map[string]any {
	client := map[string]any{
		"clientVersion": c.Version,
	}
	switch strings.ToLower(c.Name) {
	case "android":
		client["clientName"] = "ANDROID"
		client["androidSdkVersion"] = 30
	case "ios":
		client["clientName"] = "IOS"
		client["deviceModel"] = "iPhone14,3"
	case "tv_embedded":
		client["clientName"] = "TV_EMBEDDED"
	default:
		client["clientName"] = "WEB"
	}
	return map[string]any{"context": map[string]any{"client": client}, "videoId": videoID}
}

// Player вызывает /youtubei/v1/player для конкретного клиента.
func Player(f Fetcher, videoID string, c ClientConfig) ([]byte, error) {
	body, err := json.Marshal(BuildPlayerBody(videoID, c))
	if err != nil {
		return nil, err
	}
	endpoint := "https://www.youtube.com/youtubei/v1/player?key=" + url.QueryEscape(c.Key)
	resp, err := f.DoWithHeaders("POST", endpoint, bytes.NewReader(body), map[string]string{
		"Content-Type":             "application/json",
		"User-Agent":               c.UserAgent,
		"X-Youtube-Client-Name":    clientHeaderName(c),
		"X-Youtube-Client-Version": c.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("innertube player (%s): %w", c.Name, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("innertube player (%s): HTTP %d", c.Name, resp.StatusCode)
	}
	return data, nil
}

func clientHeaderName(c ClientConfig) string {
	switch strings.ToLower(c.Name) {
	case "android":
		return "3"
	case "ios":
		return "5"
	case "tv_embedded":
		return "7"
	default:
		return "1"
	}
}

// HasUsableStreams true, если хотя бы один формат имеет прямой URL без sig/s/n параметров
// (подписанные ссылки требуют JS-decipher — отдельная подфаза).
func HasUsableStreams(playerResponse []byte) bool {
	var pr struct {
		StreamingData struct {
			Formats         []struct{ URL string } `json:"formats"`
			AdaptiveFormats []struct{ URL string } `json:"adaptiveFormats"`
		} `json:"streamingData"`
	}
	if err := json.Unmarshal(playerResponse, &pr); err != nil {
		return false
	}
	ok := func(u string) bool {
		if u == "" {
			return false
		}
		parsed, err := url.Parse(u)
		if err != nil {
			return false
		}
		q := parsed.Query()
		return q.Get("signature") == "" && q.Get("s") == "" && q.Get("n") == ""
	}
	for _, f := range pr.StreamingData.Formats {
		if ok(f.URL) {
			return true
		}
	}
	for _, f := range pr.StreamingData.AdaptiveFormats {
		if ok(f.URL) {
			return true
		}
	}
	return false
}

type playabilitySnippet struct {
	PlayabilityStatus struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"playabilityStatus"`
}

// ExtractBest перебирает клиентов, возвращает первый playerResponse со статусом OK
// и usable-стримами. Если usable нет нигде — возвращает последний OK-ответ с ошибкой
// (для последующей расшифровки подписей).
func ExtractBest(f Fetcher, videoID string) (clientUsed ClientConfig, data []byte, err error) {
	var lastOK []byte
	var lastErr error
	for _, c := range Clients {
		d, err := Player(f, videoID, c)
		if err != nil {
			lastErr = err
			continue
		}
		var p playabilitySnippet
		_ = json.Unmarshal(d, &p)
		st := p.PlayabilityStatus.Status
		if st != "" && st != "OK" {
			lastErr = fmt.Errorf("клиент %s: %s (%s)", c.Name, st, p.PlayabilityStatus.Reason)
			continue
		}
		lastOK = d
		if HasUsableStreams(d) {
			return c, d, nil
		}
	}
	if lastOK != nil {
		return ClientConfig{}, lastOK, fmt.Errorf("форматы требуют расшифровки подписей (см. фазу decipher)")
	}
	return ClientConfig{}, nil, fmt.Errorf("все клиенты InnerTube вернули ошибку, последняя: %v", lastErr)
}
