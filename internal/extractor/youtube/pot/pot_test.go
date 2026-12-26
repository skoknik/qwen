package pot

import (
	"context"
	"testing"
	"time"
)

type stubPoTProvider struct {
	name      string
	clients   []string
	contexts  []Context
	calls     int
	resp      *Response
	err       error
	available bool
}

func (s *stubPoTProvider) Name() string                                        { return s.name }
func (s *stubPoTProvider) Version() string                                     { return "0.1.0" }
func (s *stubPoTProvider) BugReportLocation() string                           { return "https://example.com" }
func (s *stubPoTProvider) SupportedClients() []string                          { return s.clients }
func (s *stubPoTProvider) SupportedContexts() []Context                        { return s.contexts }
func (s *stubPoTProvider) SupportedExternalRequestFeatures() []ExternalRequestFeature { return nil }
func (s *stubPoTProvider) IsAvailable() bool                                   { return s.available }
func (s *stubPoTProvider) Close() error                                        { return nil }
func (s *stubPoTProvider) RequestPoT(_ context.Context, _ Request) (*Response, error) {
	s.calls++
	return s.resp, s.err
}

func TestManagerCacheHitBypassAndExpiry(t *testing.T) {
	now := time.Unix(1700000000, 0)
	mgr := NewManager()
	mgr.clock = func() time.Time { return now }
	if mem, ok := mgr.cacheProviders[0].(*MemoryCacheProvider); ok {
		mem.clock = func() time.Time { return now }
	}

	prov := &stubPoTProvider{
		name:      "stub-web",
		clients:   []string{"WEB"},
		contexts:  []Context{ContextGVS},
		available: true,
		resp:      &Response{PoToken: "tok_v1"},
	}
	mgr.RegisterProvider(prov)

	req := Request{
		Context:            ContextGVS,
		InternalClientName: "WEB",
		VisitorData:        "CgtxeXo%3D",
		RequestVerifyTLS:   true,
	}

	r1, err := mgr.FetchPoT(context.Background(), req)
	if err != nil || r1.PoToken != "tok_v1" || prov.calls != 1 {
		t.Fatalf("first fetch unexpected: resp=%+v err=%v calls=%d", r1, err, prov.calls)
	}

	// Второй вызов должен вернуть значение из встроенного MemoryCacheProvider.
	r2, err := mgr.FetchPoT(context.Background(), req)
	if err != nil || r2.PoToken != "tok_v1" || prov.calls != 1 {
		t.Fatalf("expected cache hit: resp=%+v err=%v calls=%d", r2, err, prov.calls)
	}

	// BypassCache принудительно запрашивает новый токен.
	prov.resp = &Response{PoToken: "tok_v2"}
	reqBypass := req
	reqBypass.BypassCache = true
	r3, err := mgr.FetchPoT(context.Background(), reqBypass)
	if err != nil || r3.PoToken != "tok_v2" || prov.calls != 2 {
		t.Fatalf("expected bypass refresh: resp=%+v err=%v calls=%d", r3, err, prov.calls)
	}

	// Истечение TTL (21600s) инвалидирует кэш.
	now = now.Add(22000 * time.Second)
	prov.resp = &Response{PoToken: "tok_v3"}
	r4, err := mgr.FetchPoT(context.Background(), req)
	if err != nil || r4.PoToken != "tok_v3" || prov.calls != 3 {
		t.Fatalf("expected expired refetch: resp=%+v err=%v calls=%d", r4, err, prov.calls)
	}
}

func TestGetWebPoContentBinding(t *testing.T) {
	b, kind := GetWebPoContentBinding(Request{
		Context:         ContextGVS,
		IsAuthenticated: true,
		DataSyncID:      "sync-123",
		VisitorData:     "vis-456",
	})
	if b != "sync-123" || kind != "datasync_id" {
		t.Fatalf("expected datasync_id binding, got %q (%s)", b, kind)
	}

	b, kind = GetWebPoContentBinding(Request{
		Context:     ContextPlayer,
		VideoID:     "dQw4w9WgXcQ",
		VisitorData: "vis-456",
	})
	if b != "dQw4w9WgXcQ" || kind != "video_id" {
		t.Fatalf("expected video_id binding, got %q (%s)", b, kind)
	}
}

func TestManagerFallbackAndNegativeExpiryNoCache(t *testing.T) {
	mgr := NewManager()
	failProv := &stubPoTProvider{
		name:      "failing",
		clients:   []string{"WEB"},
		contexts:  []Context{ContextGVS},
		available: true,
		err:       &ProviderError{Message: "network down", Expected: true},
	}
	okProv := &stubPoTProvider{
		name:      "backup",
		clients:   []string{"WEB"},
		contexts:  []Context{ContextGVS},
		available: true,
		resp:      &Response{PoToken: "ephemeral", ExpiresAt: -1},
	}
	mgr.RegisterProvider(failProv)
	mgr.RegisterProvider(okProv)
	mgr.RegisterPreference("failing", func(_ Provider, _ Request) int { return 50 })
	mgr.RegisterPreference("backup", func(_ Provider, _ Request) int { return 10 })

	req := Request{Context: ContextGVS, InternalClientName: "WEB", VisitorData: "v1", RequestVerifyTLS: true}
	r1, err := mgr.FetchPoT(context.Background(), req)
	if err != nil || r1.PoToken != "ephemeral" {
		t.Fatalf("fallback failed: resp=%+v err=%v", r1, err)
	}
	// Поскольку ExpiresAt == -1, второй запрос не должен попасть в кэш.
	_, err = mgr.FetchPoT(context.Background(), req)
	if err != nil || okProv.calls != 2 {
		t.Fatalf("expected negative ExpiresAt to skip cache, calls=%d err=%v", okProv.calls, err)
	}
}
