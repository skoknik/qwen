// Package innertube — клиент InnerTube API YouTube (аналог yt_dlp/extractor/youtube/_base.py):
// POST на /youtubei/v1/player с перебором клиентов и /youtubei/v1/browse для плейлистов.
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

// ClientConfig — описание клиента публичного плеера YouTube.
type ClientConfig struct {
	Name      string
	Key       string
	Version   string
	UserAgent string
}

var (
	Web = ClientConfig{
		Name:      "web",
		Version:   "2.20240726.00.00",
		Key:       "AIzaSyAO_FJ2SlqU8Q4STEHLGCilw_Y9_11qcW8",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
	}
	Android = ClientConfig{
		Name:      "android",
		Version:   "19.29.37",
		Key:       "AIzaSyA8eiZmM1FaDVjRy-df2KTyQ_vz_yYM39w",
		UserAgent: "com.google.android.youtube/19.29.37 (Linux; U; Android 11) gzip",
	}
	IOS = ClientConfig{
		Name:      "ios",
		Version:   "19.29.1",
		Key:       "AIzaSyOB8dxIDNNxSIjIigXIKXObCkF9QaSGoBE",
		UserAgent: "com.google.ios.youtube/19.29.1 (iPhone16,2; U; CPU iOS 17_5_1 like Mac OS X)",
	}
	TVEmbedded = ClientConfig{
		Name:      "tv_embedded",
		Version:   "2.0",
		Key:       "AIzaSyBFw0Qbyq9zTFTd-tUY6dZWTgaQzuU17R8",
		UserAgent: "Mozilla/5.0 (ChromiumStylePlatform) Cobalt/Version",
	}
)

// Clients — порядок перебора клиентов по умолчанию при фолбэке.
var Clients = []ClientConfig{IOS, Android, TVEmbedded, Web}

// ByName возвращает конфигурацию клиента по имени (ios/android/tv_embedded/web).
func ByName(name string) (ClientConfig, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "ios":
		return IOS, true
	case "android":
		return Android, true
	case "tv", "tv_embedded":
		return TVEmbedded, true
	case "web":
		return Web, true
	default:
		return ClientConfig{}, false
	}
}

// Fetcher выполняет HTTP-запросы с кастомными заголовками (интерфейс для тестов).
type Fetcher interface {
	DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error)
}

// BuildClientContext строит объект context.client для InnerTube.
func BuildClientContext(c ClientConfig) map[string]any {
	client := map[string]any{
		"clientVersion": c.Version,
		"hl":            "en",
		"gl":            "US",
	}
	switch strings.ToLower(c.Name) {
	case "android":
		client["clientName"] = "ANDROID"
		client["androidSdkVersion"] = 30
	case "ios":
		client["clientName"] = "IOS"
		client["deviceMake"] = "Apple"
		client["deviceModel"] = "iPhone16,2"
	case "tv_embedded":
		client["clientName"] = "TVHTML5_SIMPLY_EMBEDDED_PLAYER"
	default:
		client["clientName"] = "WEB"
	}
	return map[string]any{"client": client}
}

// BuildPlayerBody строит JSON-тело запроса к /youtubei/v1/player.
func BuildPlayerBody(videoID string, c ClientConfig) map[string]any {
	return map[string]any{
		"context":        BuildClientContext(c),
		"videoId":        videoID,
		"contentCheckOk": true,
		"racyCheckOk":    true,
	}
}

// BuildBrowseBody строит JSON-тело запроса к /youtubei/v1/browse (плейлисты и пагинация).
func BuildBrowseBody(browseID, continuation string, c ClientConfig) map[string]any {
	body := map[string]any{
		"context": BuildClientContext(c),
	}
	if continuation != "" {
		body["continuation"] = continuation
	} else {
		body["browseId"] = browseID
	}
	return body
}

// Player вызывает /youtubei/v1/player для конкретного клиента.
func Player(f Fetcher, videoID string, c ClientConfig) ([]byte, error) {
	return callEndpoint(f, "player", BuildPlayerBody(videoID, c), c)
}

// Browse вызывает /youtubei/v1/browse (используется для плейлистов и continuation-токенов).
func Browse(f Fetcher, browseID, continuation string, c ClientConfig) ([]byte, error) {
	return callEndpoint(f, "browse", BuildBrowseBody(browseID, continuation, c), c)
}

// BuildSearchBody строит JSON-тело запроса к /youtubei/v1/search (аналог _search.py).
func BuildSearchBody(query string, c ClientConfig) map[string]any {
	return map[string]any{
		"context": BuildClientContext(c),
		"query":   query,
	}
}

// Search вызывает /youtubei/v1/search для поиска видео по запросу (ytsearch:).
func Search(f Fetcher, query string, c ClientConfig) ([]byte, error) {
	return callEndpoint(f, "search", BuildSearchBody(query, c), c)
}

func callEndpoint(f Fetcher, ep string, payload map[string]any, c ClientConfig) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	endpoint := "https://www.youtube.com/youtubei/v1/" + ep + "?prettyPrint=false&key=" + url.QueryEscape(c.Key)
	resp, err := f.DoWithHeaders(http.MethodPost, endpoint, bytes.NewReader(body), map[string]string{
		"Content-Type":             "application/json",
		"User-Agent":               c.UserAgent,
		"Origin":                   "https://www.youtube.com",
		"X-Youtube-Client-Name":    clientHeaderName(c),
		"X-Youtube-Client-Version": c.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("innertube %s (%s): %w", ep, c.Name, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("innertube %s (%s): HTTP %d", ep, c.Name, resp.StatusCode)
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
		return "85"
	default:
		return "1"
	}
}

// HasUsableStreams проверяет, есть ли хотя бы один формат с прямым незашифрованным URL.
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
		return q.Get("s") == "" && q.Get("signature") == ""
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

// ExtractBest перебирает клиентов (или заданный список preferred), возвращает первый
// playerResponse со статусом OK и прямыми URL. Если прямых URL нет, возвращает последний OK-ответ
// для последующей расшифровки signatureCipher.
func ExtractBest(f Fetcher, videoID string, preferred ...ClientConfig) (ClientConfig, []byte, error) {
	list := preferred
	if len(list) == 0 {
		list = Clients
	}
	var lastClient ClientConfig
	var lastOK []byte
	var lastErr error
	for _, c := range list {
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
		lastClient = c
		if HasUsableStreams(d) {
			return c, d, nil
		}
	}
	if lastOK != nil {
		return lastClient, lastOK, fmt.Errorf("форматы требуют расшифровки подписи")
	}
	return ClientConfig{}, nil, fmt.Errorf("все клиенты InnerTube вернули ошибку, последняя: %v", lastErr)
}
