package pot

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Context определяет контекст использования PO Token (gvs, player, subs).
type Context string

const (
	ContextGVS    Context = "gvs"
	ContextPlayer Context = "player"
	ContextSubs   Context = "subs"
)

// ExternalRequestFeature описывает сетевые возможности внешнего провайдера PO Token.
type ExternalRequestFeature string

const (
	ProxySchemeHTTP        ExternalRequestFeature = "proxy_scheme_http"
	SourceAddress          ExternalRequestFeature = "source_address"
	DisableTLSVerification ExternalRequestFeature = "disable_tls_verification"
)

// Request — запрос на получение PO Token (аналог PoTokenRequest).
type Request struct {
	Context              Context
	InternalClientName   string
	InnertubeContext     map[string]any
	VideoID              string
	VisitorData          string
	DataSyncID           string
	IsAuthenticated      bool
	BypassCache          bool
	RequestProxy         string
	RequestHeaders       map[string]string
	RequestSourceAddress string
	RequestVerifyTLS     bool
}

// Response — ответ провайдера PO Token (аналог PoTokenResponse).
// ExpiresAt == 0 означает использование DefaultTTL из CacheSpec;
// ExpiresAt < 0 запрещает кэширование этого ответа.
type Response struct {
	PoToken   string `json:"po_token"`
	ExpiresAt int64  `json:"expires_at,omitempty"`
}

// ProviderError — ошибка получения PO Token; инициирует fallback на следующий провайдер.
type ProviderError struct {
	Message           string
	Expected          bool
	BugReportLocation string
	Cause             error
}

func (e *ProviderError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("pot provider error: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("pot provider error: %s", e.Message)
}

func (e *ProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// RejectedRequestError сигнализирует, что провайдер отклоняет конкретный Request.
type RejectedRequestError struct {
	Message  string
	Expected bool
}

func (e *RejectedRequestError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("pot request rejected: %s", e.Message)
}

// Provider — интерфейс провайдера PO Token (аналог PoTokenProvider).
type Provider interface {
	Name() string
	Version() string
	BugReportLocation() string
	SupportedClients() []string
	SupportedContexts() []Context
	SupportedExternalRequestFeatures() []ExternalRequestFeature
	IsAvailable() bool
	RequestPoT(ctx context.Context, req Request) (*Response, error)
	Close() error
}

// PreferenceFn задаёт приоритет провайдера PO Token (чем выше, тем раньше вызывается).
type PreferenceFn func(p Provider, req Request) int

// Manager оркестрирует поиск в кэше, выбор провайдера PO Token по приоритету и запись в кэш.
type Manager struct {
	mu             sync.RWMutex
	providers      []Provider
	preferences    map[string][]PreferenceFn
	cacheProviders []CacheProvider
	cachePrefs     map[string][]CachePreferenceFn
	cacheSpecs     []CacheSpecProvider
	clock          func() time.Time
}

// NewManager создаёт Manager с предзарегистрированным встроенным MemoryCacheProvider
// (приоритет 10000) и WebPoCacheSpecProvider.
func NewManager() *Manager {
	m := &Manager{
		preferences: map[string][]PreferenceFn{},
		cachePrefs:  map[string][]CachePreferenceFn{},
		clock:       time.Now,
	}
	mem := NewMemoryCacheProvider(256)
	m.RegisterCacheProvider(mem)
	m.RegisterCachePreference(mem.Name(), func(_ CacheProvider, _ Request) int {
		return DefaultMemoryCachePriority
	})
	m.RegisterCacheSpec(WebPoCacheSpecProvider{})
	return m
}

// DefaultManager — глобальный менеджер PO Token.
var DefaultManager = NewManager()

// RegisterProvider регистрирует провайдер PO Token в DefaultManager.
func RegisterProvider(p Provider) { DefaultManager.RegisterProvider(p) }

// RegisterPreference регистрирует приоритет провайдера PO Token в DefaultManager.
func RegisterPreference(name string, fn PreferenceFn) { DefaultManager.RegisterPreference(name, fn) }

// RegisterCacheProvider регистрирует провайдер кэша в DefaultManager.
func RegisterCacheProvider(cp CacheProvider) { DefaultManager.RegisterCacheProvider(cp) }

// RegisterCachePreference регистрирует приоритет кэш-провайдера в DefaultManager.
func RegisterCachePreference(name string, fn CachePreferenceFn) {
	DefaultManager.RegisterCachePreference(name, fn)
}

// RegisterCacheSpec регистрирует генератор CacheSpec в DefaultManager.
func RegisterCacheSpec(sp CacheSpecProvider) { DefaultManager.RegisterCacheSpec(sp) }

func (m *Manager) RegisterProvider(p Provider) {
	if p == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, existing := range m.providers {
		if existing.Name() == p.Name() {
			m.providers[i] = p
			return
		}
	}
	m.providers = append(m.providers, p)
}

func (m *Manager) RegisterPreference(name string, fn PreferenceFn) {
	if name == "" || fn == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.preferences[name] = append(m.preferences[name], fn)
}

func (m *Manager) RegisterCacheProvider(cp CacheProvider) {
	if cp == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, existing := range m.cacheProviders {
		if existing.Name() == cp.Name() {
			m.cacheProviders[i] = cp
			return
		}
	}
	m.cacheProviders = append(m.cacheProviders, cp)
}

func (m *Manager) RegisterCachePreference(name string, fn CachePreferenceFn) {
	if name == "" || fn == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cachePrefs[name] = append(m.cachePrefs[name], fn)
}

func (m *Manager) RegisterCacheSpec(sp CacheSpecProvider) {
	if sp == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, existing := range m.cacheSpecs {
		if existing.Name() == sp.Name() {
			m.cacheSpecs[i] = sp
			return
		}
	}
	m.cacheSpecs = append(m.cacheSpecs, sp)
}

// Close закрывает все провайдеры токенов и кэша.
func (m *Manager) Close() error {
	m.mu.RLock()
	ps := slices.Clone(m.providers)
	cps := slices.Clone(m.cacheProviders)
	m.mu.RUnlock()

	var firstErr error
	for _, p := range ps {
		if err := p.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	for _, cp := range cps {
		if err := cp.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// FetchPoT получает PO Token для запроса req:
//  1. Если !BypassCache — проверяет CacheProvider в порядке убывания приоритета.
//  2. При промахе перебирает совместимые Provider по убыванию приоритета.
//  3. Сохраняет токен в кэш (если ExpiresAt >= 0 и найден CacheSpec).
func (m *Manager) FetchPoT(ctx context.Context, req Request) (*Response, error) {
	spec := m.findCacheSpec(req)
	var cacheKey string
	var caches []CacheProvider
	if spec != nil {
		cacheKey = spec.BuildCacheKey()
		caches = m.orderedCaches(req)
		if !req.BypassCache {
			for _, cp := range caches {
				if tok, ok := cp.Get(cacheKey); ok && tok != "" {
					return &Response{PoToken: tok}, nil
				}
			}
		}
	}

	providers := m.orderedProviders(req)
	var lastErr error
	for _, p := range providers {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !providerMatchesRequest(p, req) {
			continue
		}
		resp, err := p.RequestPoT(ctx, req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp == nil || strings.TrimSpace(resp.PoToken) == "" {
			lastErr = &ProviderError{Message: "empty PO token response", Expected: false}
			continue
		}
		// Кэшируем только если ExpiresAt >= 0 (отрицательный ExpiresAt отключает кэш).
		if spec != nil && resp.ExpiresAt >= 0 && len(caches) > 0 {
			exp := resp.ExpiresAt
			if exp == 0 {
				ttl := spec.DefaultTTL
				if ttl <= 0 {
					ttl = 21600
				}
				exp = m.nowUnix() + ttl
			}
			for i, cp := range caches {
				cp.Store(cacheKey, resp.PoToken, exp)
				if spec.WritePolicy == WriteFirst && i == 0 {
					break
				}
			}
		}
		return resp, nil
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, &ProviderError{
		Message:  fmt.Sprintf("no PO token provider available for client %q (%s)", req.InternalClientName, req.Context),
		Expected: true,
	}
}

func (m *Manager) nowUnix() int64 {
	if m.clock != nil {
		return m.clock().Unix()
	}
	return time.Now().Unix()
}

func (m *Manager) findCacheSpec(req Request) *CacheSpec {
	m.mu.RLock()
	specs := slices.Clone(m.cacheSpecs)
	m.mu.RUnlock()
	for _, sp := range specs {
		if cs := sp.GenerateCacheSpec(req); cs != nil {
			return cs
		}
	}
	return nil
}

func (m *Manager) orderedCaches(req Request) []CacheProvider {
	type scored struct {
		cp    CacheProvider
		score int
		order int
	}
	m.mu.RLock()
	list := make([]scored, 0, len(m.cacheProviders))
	for i, cp := range m.cacheProviders {
		if !cp.IsAvailable() {
			continue
		}
		total := 0
		for _, fn := range m.cachePrefs[cp.Name()] {
			total += fn(cp, req)
		}
		list = append(list, scored{cp: cp, score: total, order: i})
	}
	m.mu.RUnlock()

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].order < list[j].order
	})
	out := make([]CacheProvider, len(list))
	for i, item := range list {
		out[i] = item.cp
	}
	return out
}

func (m *Manager) orderedProviders(req Request) []Provider {
	type scored struct {
		p     Provider
		score int
		order int
	}
	m.mu.RLock()
	list := make([]scored, 0, len(m.providers))
	for i, p := range m.providers {
		if !p.IsAvailable() {
			continue
		}
		total := 0
		for _, fn := range m.preferences[p.Name()] {
			total += fn(p, req)
		}
		list = append(list, scored{p: p, score: total, order: i})
	}
	m.mu.RUnlock()

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].order < list[j].order
	})
	out := make([]Provider, len(list))
	for i, item := range list {
		out[i] = item.p
	}
	return out
}

func providerMatchesRequest(p Provider, req Request) bool {
	if clients := p.SupportedClients(); len(clients) > 0 {
		clientName := strings.ToUpper(strings.TrimSpace(req.InternalClientName))
		if clientName == "" {
			clientName = strings.ToUpper(strings.TrimSpace(TraverseMap(req.InnertubeContext, "client", "clientName")))
		}
		matched := false
		for _, c := range clients {
			if strings.EqualFold(c, clientName) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if ctxs := p.SupportedContexts(); len(ctxs) > 0 {
		if !slices.Contains(ctxs, req.Context) {
			return false
		}
	}
	if feats := p.SupportedExternalRequestFeatures(); len(feats) > 0 {
		if req.RequestProxy != "" && !slices.Contains(feats, ProxySchemeHTTP) {
			return false
		}
		if req.RequestSourceAddress != "" && !slices.Contains(feats, SourceAddress) {
			return false
		}
		if !req.RequestVerifyTLS && !slices.Contains(feats, DisableTLSVerification) {
			return false
		}
	}
	return true
}
