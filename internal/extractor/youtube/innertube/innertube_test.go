package innertube

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeFetcher struct {
	responses map[string]string // подстрока URL -> тело
	calls     []string
}

func (f *fakeFetcher) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	f.calls = append(f.calls, rawURL)
	for sub, resp := range f.responses {
		if strings.Contains(rawURL, sub) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader([]byte(resp)))}, nil
		}
	}
	return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader("{}"))}, nil
}

const okResp = `{"playabilityStatus":{"status":"OK"},"streamingData":{"formats":[{"url":"https://cdn.example/v?itag=18"}]}}`
const signedResp = `{"playabilityStatus":{"status":"OK"},"streamingData":{"formats":[{"url":"https://cdn.example/v?signature=abc&n=xyz"}]}}`
const botResp = `{"playabilityStatus":{"status":"LOGIN_REQUIRED","reason":"Sign in to confirm you're not a bot"}}`

func TestExtractBestFallsToWorkingClient(t *testing.T) {
	// android отдаёт bot-check, ios — usable streams
	f := &fakeFetcher{}
	// перехитрее: одна заглушка на все — используем очередь
	q := &queueFetcher{responses: []string{botResp, okResp}}
	clientUsed, data, err := ExtractBest(q, "vid")
	_ = f
	if err != nil {
		t.Fatal(err)
	}
	if clientUsed.Name != "ios" {
		t.Errorf("expected ios fallback, got %s", clientUsed.Name)
	}
	if !bytes.Contains(data, []byte("itag=18")) {
		t.Errorf("wrong payload: %s", data)
	}
}

type queueFetcher struct {
	responses []string
	i         int
}

func (q *queueFetcher) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	var resp string
	if q.i < len(q.responses) {
		resp = q.responses[q.i]
	} else {
		resp = botResp
	}
	q.i++
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(resp))}, nil
}

func TestExtractBestSignedOnly(t *testing.T) {
	q := &queueFetcher{responses: []string{signedResp, signedResp, signedResp, signedResp}}
	_, data, err := ExtractBest(q, "vid")
	if err == nil {
		t.Fatal("expected decipher-required error")
	}
	if data == nil {
		t.Error("data should still be returned for decipher stage")
	}
}

func TestHasUsableStreams(t *testing.T) {
	if !HasUsableStreams([]byte(okResp)) {
		t.Error("okResp should be usable")
	}
	if HasUsableStreams([]byte(signedResp)) {
		t.Error("signedResp should NOT be usable")
	}
}

func TestBuildPlayerBody(t *testing.T) {
	b := BuildPlayerBody("vid123", Android)
	ctx := b["context"].(map[string]any)
	cl := ctx["client"].(map[string]any)
	if cl["clientName"] != "ANDROID" || cl["clientVersion"] != Android.Version {
		t.Errorf("bad body: %v", cl)
	}
	if b["videoId"] != "vid123" {
		t.Error("videoId missing")
	}
}
