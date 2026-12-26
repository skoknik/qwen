package networking

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRequestHandlersUrllibRequestsCurlCFFIWebsockets(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-UA", r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte("ok"))
	}))
	defer ts.Close()

	uRH := NewUrllibRH(5 * time.Second)
	resp, err := uRH.Send(&Request{URL: ts.URL})
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("UrllibRH failed: resp=%+v err=%v", resp, err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if string(body) != "ok" {
		t.Fatalf("unexpected body: %q", string(body))
	}

	cRH := NewCurlCFFIRH("chrome", 5*time.Second)
	cResp, err := cRH.Send(&Request{URL: ts.URL})
	if err != nil || !strings.Contains(cResp.Headers.Get("X-UA"), "Chrome") {
		t.Fatalf("CurlCFFIRH failed to inject Chrome UA: headers=%v err=%v", cResp.Headers, err)
	}
	_ = cResp.Body.Close()

	wsRH := &WebsocketsRH{}
	if !wsRH.Supports("wss://example.com/live") || wsRH.Supports("https://example.com") {
		t.Fatalf("WebsocketsRH.Supports unexpected")
	}
	if CurlCffiPreference(cRH, nil) <= RequestsPreference(NewRequestsRH(time.Second), nil) {
		t.Fatalf("expected CurlCFFIRH preference > RequestsRH preference")
	}
}
