package innertube

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

type mockFetcher struct {
	responses map[string]string
	calls     []string
}

func (m *mockFetcher) DoWithHeaders(method, rawURL string, body io.Reader, headers map[string]string) (*http.Response, error) {
	cl := headers["X-Youtube-Client-Name"]
	m.calls = append(m.calls, cl)
	payload, ok := m.responses[cl]
	if !ok {
		return &http.Response{
			StatusCode: 500,
			Body:       io.NopCloser(bytes.NewBufferString(`{}`)),
		}, nil
	}
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewBufferString(payload)),
	}, nil
}

func TestExtractBestFallback(t *testing.T) {
	mf := &mockFetcher{
		responses: map[string]string{
			"5": `{"playabilityStatus":{"status":"LOGIN_REQUIRED","reason":"bot check"}}`,
			"3": `{"playabilityStatus":{"status":"OK"},"streamingData":{"formats":[{"url":"https://rr1.googlevideo.com/videoplayback?itag=18"}]}}`,
		},
	}
	client, data, err := ExtractBest(mf, "dQw4w9WgXcQ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.Name != "android" {
		t.Fatalf("expected android fallback, got %s", client.Name)
	}
	if !HasUsableStreams(data) {
		t.Fatal("expected usable streams")
	}
}

func TestBuildBrowseBody(t *testing.T) {
	b1 := BuildBrowseBody("VLPL123", "", Web)
	if b1["browseId"] != "VLPL123" {
		t.Fatalf("unexpected browseId: %+v", b1)
	}
	b2 := BuildBrowseBody("VLPL123", "CONT_TOK", Web)
	if b2["continuation"] != "CONT_TOK" {
		t.Fatalf("unexpected continuation: %+v", b2)
	}
}
