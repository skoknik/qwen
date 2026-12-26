package networking

import "strings"

// ImpersonateProfile описывает профиль заголовков браузера (--impersonate).
// Аналог yt_dlp/networking/impersonate.py.
type ImpersonateProfile struct {
	Target    string
	UserAgent string
	Headers   map[string]string
}

var profiles = map[string]ImpersonateProfile{
	"chrome": {
		Target:    "chrome-126",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36",
		Headers: map[string]string{
			"Accept":             "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
			"Accept-Language":    "en-US,en;q=0.9",
			"Sec-Ch-Ua":          `"Not/A)Brand";v="8", "Chromium";v="126", "Google Chrome";v="126"`,
			"Sec-Ch-Ua-Mobile":   "?0",
			"Sec-Ch-Ua-Platform": `"Windows"`,
			"Sec-Fetch-Dest":     "document",
			"Sec-Fetch-Mode":     "navigate",
		},
	},
	"firefox": {
		Target:    "firefox-128",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:128.0) Gecko/20100101 Firefox/128.0",
		Headers: map[string]string{
			"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			"Accept-Language": "en-US,en;q=0.5",
			"DNT":             "1",
		},
	},
	"safari": {
		Target:    "safari-17",
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_5) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Safari/605.1.15",
		Headers: map[string]string{
			"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
			"Accept-Language": "en-US,en;q=0.9",
		},
	},
}

// GetProfile возвращает профиль браузера по имени (chrome, firefox, safari).
func GetProfile(name string) (ImpersonateProfile, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if idx := strings.IndexByte(key, '-'); idx > 0 {
		key = key[:idx]
	}
	p, ok := profiles[key]
	return p, ok
}
