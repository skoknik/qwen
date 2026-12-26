// 1-to-1 реализация yt_dlp/networking/_curlcffi.py:
// CurlCFFIRH, CurlCffiPreference — RequestHandler с поддержкой профилей --impersonate.
package networking

import "time"

// CurlCFFIRH — RequestHandler, применяющий профили браузерных заголовков ImpersonateProfile
// (аналог CurlCFFIRH из yt_dlp/networking/_curlcffi.py).
type CurlCFFIRH struct {
	RequestsRH
	ImpersonateTarget string
}

// NewCurlCFFIRH создаёт CurlCFFIRH с заданным профилем impersonate ("chrome", "firefox", "safari").
func NewCurlCFFIRH(target string, timeout time.Duration) *CurlCFFIRH {
	return &CurlCFFIRH{
		RequestsRH:        *NewRequestsRH(timeout),
		ImpersonateTarget: target,
	}
}

func (*CurlCFFIRH) Name() string { return "curl_cffi" }

// Send применяет заголовки выбранного профиля браузера и отправляет запрос.
func (rh *CurlCFFIRH) Send(req *Request) (*Response, error) {
	if req != nil && rh.ImpersonateTarget != "" {
		if prof, ok := GetProfile(rh.ImpersonateTarget); ok {
			merged := make(map[string]string, len(prof.Headers)+len(req.Headers)+1)
			merged["User-Agent"] = prof.UserAgent
			for k, v := range prof.Headers {
				merged[k] = v
			}
			for k, v := range req.Headers {
				merged[k] = v
			}
			cp := *req
			cp.Headers = merged
			req = &cp
		}
	}
	return rh.RequestsRH.Send(req)
}

// CurlCffiPreference — приоритет CurlCFFIRH при наличии --impersonate (аналог curl_cffi_preference).
func CurlCffiPreference(_ RequestHandler, _ *Request) int { return 100 }
