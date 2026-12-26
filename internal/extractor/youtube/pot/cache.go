package pot

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"
)

// CacheWritePolicy определяет политику записи токенов в иерархию кэш-провайдеров.
type CacheWritePolicy string

const (
	WriteFirst CacheWritePolicy = "write_first"
	WriteAll   CacheWritePolicy = "write_all"
)

// CacheSpec описывает ключ кэширования, TTL по умолчанию и политику записи для запроса PO Token.
type CacheSpec struct {
	KeyBindings map[string]string
	DefaultTTL  int64 // секунды (по умолчанию 21600 = 6 часов)
	WritePolicy CacheWritePolicy
}

// BuildCacheKey формирует детерминированный SHA-256 ключ из KeyBindings.
func (s CacheSpec) BuildCacheKey() string {
	keys := make([]string, 0, len(s.KeyBindings))
	for k := range s.KeyBindings {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(s.KeyBindings[k])
		sb.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

// CacheProvider — интерфейс провайдера кэша PO Token (аналог PoTokenCacheProvider).
type CacheProvider interface {
	Name() string
	Version() string
	IsAvailable() bool
	Get(key string) (string, bool)
	Store(key, value string, expiresAt int64)
	Delete(key string)
	Close() error
}

// CacheSpecProvider — интерфейс генератора CacheSpec для конкретного типа запросов.
type CacheSpecProvider interface {
	Name() string
	Version() string
	GenerateCacheSpec(req Request) *CacheSpec
}

// CachePreferenceFn задаёт приоритет провайдера кэша (built-in MemoryCache имеет приоритет 10000).
type CachePreferenceFn func(p CacheProvider, req Request) int

const DefaultMemoryCachePriority = 10000

type cacheEntry struct {
	value     string
	expiresAt int64
	lastUsed  int64
}

// MemoryCacheProvider — встроенный потокобезопасный LRU/TTL кэш в памяти
// с приоритетом 10000 (согласно pot/README.md).
type MemoryCacheProvider struct {
	mu      sync.Mutex
	entries map[string]*cacheEntry
	maxSize int
	clock   func() time.Time
	seq     int64
}

// NewMemoryCacheProvider создаёт новый встроенный MemoryCacheProvider.
func NewMemoryCacheProvider(maxSize int) *MemoryCacheProvider {
	if maxSize <= 0 {
		maxSize = 256
	}
	return &MemoryCacheProvider{
		entries: make(map[string]*cacheEntry, maxSize),
		maxSize: maxSize,
		clock:   time.Now,
	}
}

func (m *MemoryCacheProvider) Name() string      { return "memory" }
func (m *MemoryCacheProvider) Version() string   { return "1.0.0" }
func (m *MemoryCacheProvider) IsAvailable() bool { return true }
func (m *MemoryCacheProvider) Close() error      { return nil }

func (m *MemoryCacheProvider) nowUnix() int64 {
	if m.clock != nil {
		return m.clock().Unix()
	}
	return time.Now().Unix()
}

// Get возвращает значение из кэша, строго соблюдая expires_at.
func (m *MemoryCacheProvider) Get(key string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ent, ok := m.entries[key]
	if !ok {
		return "", false
	}
	if ent.expiresAt <= m.nowUnix() {
		delete(m.entries, key)
		return "", false
	}
	m.seq++
	ent.lastUsed = m.seq
	return ent.value, true
}

// Store сохраняет PO Token в кэше с обязательным сроком истечения expiresAt (Unix seconds).
func (m *MemoryCacheProvider) Store(key, value string, expiresAt int64) {
	if expiresAt <= m.nowUnix() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.entries) >= m.maxSize {
		if _, exists := m.entries[key]; !exists {
			m.evictOneLocked()
		}
	}
	m.seq++
	m.entries[key] = &cacheEntry{
		value:     value,
		expiresAt: expiresAt,
		lastUsed:  m.seq,
	}
}

// Delete удаляет запись из кэша.
func (m *MemoryCacheProvider) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.entries, key)
}

func (m *MemoryCacheProvider) evictOneLocked() {
	now := m.nowUnix()
	var oldestKey string
	var oldestSeq int64 = -1
	for k, e := range m.entries {
		if e.expiresAt <= now {
			delete(m.entries, k)
			return
		}
		if oldestSeq == -1 || e.lastUsed < oldestSeq {
			oldestSeq = e.lastUsed
			oldestKey = k
		}
	}
	if oldestKey != "" {
		delete(m.entries, oldestKey)
	}
}

// WebPoCacheSpecProvider — встроенный генератор CacheSpec для WebPO-клиентов
// (WEB, MWEB, TVHTML5 и др.) с TTL по умолчанию 21600 секунд (6 часов).
type WebPoCacheSpecProvider struct{}

func (WebPoCacheSpecProvider) Name() string    { return "webpo" }
func (WebPoCacheSpecProvider) Version() string { return "1.0.0" }

// GenerateCacheSpec возвращает CacheSpec для WebPO-запросов или nil для несовместимых клиентов.
func (WebPoCacheSpecProvider) GenerateCacheSpec(req Request) *CacheSpec {
	clientName := TraverseMap(req.InnertubeContext, "client", "clientName")
	if clientName == "" {
		clientName = req.InternalClientName
	}
	if !IsWebPOClient(clientName) {
		return nil
	}
	binding, bindingType := GetWebPoContentBinding(req)
	if binding == "" {
		return nil
	}
	return &CacheSpec{
		KeyBindings: map[string]string{
			"client_name":     strings.ToUpper(clientName),
			"context":         string(req.Context),
			"binding_type":    bindingType,
			"content_binding": binding,
			"ip":              TraverseMap(req.InnertubeContext, "client", "remoteHost"),
			"source_address":  req.RequestSourceAddress,
			"proxy":           req.RequestProxy,
		},
		DefaultTTL:  21600,
		WritePolicy: WriteAll,
	}
}
