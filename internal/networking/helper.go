// Вспомогательные сетевые функции: выбор прокси, SOCKS-диалер и нормализация заголовков
// (1-to-1 аналог yt_dlp/networking/_helper.py).
package networking

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/godl/godl/internal/socks"
)

// SelectProxy подбирает прокси-URL для заданной схемы запроса из карты proxies (http/https/all).
func SelectProxy(rawURL string, proxies map[string]string) string {
	if len(proxies) == 0 {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return proxies["all"]
	}
	scheme := strings.ToLower(u.Scheme)
	if p := proxies[scheme]; p != "" {
		return p
	}
	return proxies["all"]
}

// ConfigureTransportProxy подключает HTTP/HTTPS или SOCKS4/4a/5 прокси к http.Transport.
func ConfigureTransportProxy(tr *http.Transport, proxyURL string) error {
	if proxyURL == "" || tr == nil {
		return nil
	}
	low := strings.ToLower(proxyURL)
	if strings.HasPrefix(low, "socks4") || strings.HasPrefix(low, "socks5") {
		d, err := socks.ParseProxyURL(proxyURL)
		if err != nil {
			return err
		}
		tr.Proxy = nil
		tr.DialContext = d.DialContext
		return nil
	}
	pu, err := url.Parse(proxyURL)
	if err != nil {
		return err
	}
	tr.Proxy = http.ProxyURL(pu)
	return nil
}

// MergeHeaders объединяет базовые и переопределяющие HTTP-заголовки без учёта регистра ключей.
func MergeHeaders(base, override map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(override))
	canon := map[string]string{}
	for k, v := range base {
		lk := strings.ToLower(k)
		canon[lk] = k
		out[k] = v
	}
	for k, v := range override {
		lk := strings.ToLower(k)
		if prev, exists := canon[lk]; exists && prev != k {
			delete(out, prev)
		}
		canon[lk] = k
		out[k] = v
	}
	return out
}
