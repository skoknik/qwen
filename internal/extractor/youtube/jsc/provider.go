// Package jsc — 1-to-1 реализация YouTube JS Challenge Provider Framework
// (аналог yt_dlp/extractor/youtube/jsc/provider.py).
//
// Обеспечивает плагинную архитектуру решения n- и sig-JS-челленджей YouTube:
//   - публичные типы ChallengeType, ChallengeRequest, ChallengeResponse,
//     ProviderError, RejectedRequestError, ProviderResponse;
//   - реестр провайдеров RegisterProvider / RegisterPreference с приоритетами
//     и автоматическим fallback между провайдерами;
//   - встроенный pure-Go провайдер JSInterpProvider (через internal/jsinterp);
//   - провайдер внешних JS-рантаймов ExternalProvider (deno/node/quickjs/bun)
//     с поддержкой --extractor-args "youtubejsc-<provider>:...".
package jsc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/godl/godl/internal/jsinterp"
)

// ChallengeType определяет тип JS-челленджа YouTube (n-параметр или cipher signature).
type ChallengeType string

const (
	ChallengeTypeN   ChallengeType = "n"
	ChallengeTypeSig ChallengeType = "sig"
)

// ChallengeInput — входные данные для одного запроса решения JS-челленджа.
type ChallengeInput struct {
	PlayerURL  string   `json:"player_url"`
	Challenges []string `json:"challenges"`
}

// ChallengeRequest описывает один запрос к JS Challenge Provider.
type ChallengeRequest struct {
	Type    ChallengeType  `json:"type"`
	VideoID string         `json:"video_id,omitempty"`
	Input   ChallengeInput `json:"input"`
}

// NChallengeOutput — отображение исходных n-параметров в расшифрованные.
type NChallengeOutput struct {
	Results map[string]string `json:"results"`
}

// SigChallengeOutput — отображение исходных s-подписей в расшифрованные.
type SigChallengeOutput struct {
	Results map[string]string `json:"results"`
}

// ChallengeResponse содержит результат решения одного ChallengeRequest.
type ChallengeResponse struct {
	Type    ChallengeType     `json:"type"`
	Results map[string]string `json:"results"`
}

// ProviderError — ошибка провайдера; при её возврате менеджер переходит к следующему провайдеру.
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
		return fmt.Sprintf("jsc provider error: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("jsc provider error: %s", e.Message)
}

func (e *ProviderError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// RejectedRequestError сигнализирует, что провайдер не поддерживает данный запрос.
type RejectedRequestError struct {
	Message  string
	Expected bool
}

func (e *RejectedRequestError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("jsc request rejected: %s", e.Message)
}

// ProviderResponse — результат обработки одного ChallengeRequest провайдером.
type ProviderResponse struct {
	Request  ChallengeRequest
	Response *ChallengeResponse
	Error    error
}

// Logger — интерфейс логирования согласно Logging Guidelines (info/debug/trace).
type Logger interface {
	Info(msg string)
	Debug(msg string)
	Trace(msg string)
}

// PlayerFetcher загружает и кэширует JS-код YouTube player.js.
type PlayerFetcher func(ctx context.Context, videoID, playerURL string) (string, error)

// ConfigArgs хранит аргументы вида --extractor-args "youtubejsc-<provider>:key=val".
type ConfigArgs map[string]map[string][]string

// Get возвращает значения аргумента для провайдера providerKey или defaultVal.
func (c ConfigArgs) Get(providerKey, argKey string, defaultVal []string) []string {
	if c == nil {
		return defaultVal
	}
	pk := strings.ToLower(strings.TrimSpace(providerKey))
	if !strings.HasPrefix(pk, "youtubejsc-") {
		pk = "youtubejsc-" + pk
	}
	if m, ok := c[pk]; ok {
		if vals, ok2 := m[strings.ToLower(argKey)]; ok2 && len(vals) > 0 {
			return vals
		}
	}
	return defaultVal
}

// Provider — интерфейс JS Challenge Provider (аналог JsChallengeProvider).
type Provider interface {
	Name() string
	Version() string
	BugReportLocation() string
	SupportedTypes() []ChallengeType
	IsAvailable() bool
	BulkSolve(ctx context.Context, reqs []ChallengeRequest) []ProviderResponse
	Close() error
}

// PreferenceFn вычисляет приоритет провайдера для пачки запросов (чем выше, тем раньше вызывается).
type PreferenceFn func(p Provider, reqs []ChallengeRequest) int

// Registry управляет зарегистрированными JSC-провайдерами и их приоритетами.
type Registry struct {
	mu          sync.RWMutex
	providers   []Provider
	preferences map[string][]PreferenceFn
}

// NewRegistry создаёт новый пустой реестр JSC-провайдеров.
func NewRegistry() *Registry {
	return &Registry{
		preferences: map[string][]PreferenceFn{},
	}
}

// DefaultRegistry — глобальный реестр провайдеров (по аналогии с декораторами @register_provider).
var DefaultRegistry = NewRegistry()

// RegisterProvider регистрирует провайдер в DefaultRegistry.
func RegisterProvider(p Provider) {
	DefaultRegistry.RegisterProvider(p)
}

// RegisterPreference регистрирует функцию приоритета для провайдера в DefaultRegistry.
func RegisterPreference(providerName string, fn PreferenceFn) {
	DefaultRegistry.RegisterPreference(providerName, fn)
}

// RegisterProvider добавляет или заменяет провайдер с тем же именем.
func (r *Registry) RegisterProvider(p Provider) {
	if p == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, existing := range r.providers {
		if existing.Name() == p.Name() {
			r.providers[i] = p
			return
		}
	}
	r.providers = append(r.providers, p)
}

// RegisterPreference добавляет функцию приоритета для указанного провайдера.
func (r *Registry) RegisterPreference(providerName string, fn PreferenceFn) {
	if fn == nil || providerName == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.preferences[providerName] = append(r.preferences[providerName], fn)
}

// Providers возвращает копию списка всех зарегистрированных провайдеров.
func (r *Registry) Providers() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Provider, len(r.providers))
	copy(out, r.providers)
	return out
}

// Close закрывает все зарегистрированные провайдеры.
func (r *Registry) Close() error {
	r.mu.RLock()
	ps := make([]Provider, len(r.providers))
	copy(ps, r.providers)
	r.mu.RUnlock()

	var firstErr error
	for _, p := range ps {
		if err := p.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Solve решает пачку ChallengeRequest, перебирая доступные провайдеры по убыванию приоритета
// и автоматически переходя к следующему провайдеру при ProviderError / RejectedRequestError.
func (r *Registry) Solve(ctx context.Context, reqs []ChallengeRequest) []ProviderResponse {
	results := make([]ProviderResponse, len(reqs))
	pendingIdx := make([]int, 0, len(reqs))
	for i, req := range reqs {
		results[i] = ProviderResponse{Request: req}
		pendingIdx = append(pendingIdx, i)
	}
	if len(pendingIdx) == 0 {
		return results
	}

	type scored struct {
		p     Provider
		score int
		order int
	}

	r.mu.RLock()
	cands := make([]scored, 0, len(r.providers))
	for idx, p := range r.providers {
		if !p.IsAvailable() {
			continue
		}
		total := 0
		for _, fn := range r.preferences[p.Name()] {
			total += fn(p, reqs)
		}
		cands = append(cands, scored{p: p, score: total, order: idx})
	}
	r.mu.RUnlock()

	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].order < cands[j].order
	})

	for _, cand := range cands {
		if len(pendingIdx) == 0 {
			break
		}
		if ctx.Err() != nil {
			for _, idx := range pendingIdx {
				results[idx].Error = ctx.Err()
			}
			return results
		}

		supported := cand.p.SupportedTypes()
		var batch []ChallengeRequest
		var batchOrigIdx []int
		for _, idx := range pendingIdx {
			req := reqs[idx]
			if supportsType(supported, req.Type) {
				batch = append(batch, req)
				batchOrigIdx = append(batchOrigIdx, idx)
			}
		}
		if len(batch) == 0 {
			continue
		}

		resps := cand.p.BulkSolve(ctx, batch)
		solvedSet := map[int]bool{}
		for i, origIdx := range batchOrigIdx {
			if i >= len(resps) {
				continue
			}
			resp := resps[i]
			if resp.Error == nil && resp.Response != nil {
				results[origIdx] = resp
				solvedSet[origIdx] = true
			} else if resp.Error != nil {
				results[origIdx].Error = resp.Error
			}
		}

		nextPending := make([]int, 0, len(pendingIdx))
		for _, idx := range pendingIdx {
			if !solvedSet[idx] {
				nextPending = append(nextPending, idx)
			}
		}
		pendingIdx = nextPending
	}

	for _, idx := range pendingIdx {
		if results[idx].Error == nil {
			results[idx].Error = &ProviderError{
				Message:  fmt.Sprintf("no available JS challenge provider solved %q challenge", reqs[idx].Type),
				Expected: true,
			}
		}
	}
	return results
}

func supportsType(supported []ChallengeType, target ChallengeType) bool {
	if len(supported) == 0 {
		return true
	}
	for _, t := range supported {
		if t == target {
			return true
		}
	}
	return false
}

// JSInterpProvider — встроенный pure-Go провайдер, решающий n и sig челленджи
// через internal/jsinterp без внешних JS-рантаймов.
type JSInterpProvider struct {
	FetchPlayer PlayerFetcher
	Logger      Logger
}

// NewJSInterpProvider создаёт встроенный pure-Go JSInterpProvider.
func NewJSInterpProvider(fetcher PlayerFetcher) *JSInterpProvider {
	return &JSInterpProvider{FetchPlayer: fetcher}
}

func (p *JSInterpProvider) Name() string        { return "jsinterp" }
func (p *JSInterpProvider) Version() string     { return "1.0.0" }
func (p *JSInterpProvider) BugReportLocation() string {
	return "https://github.com/godl/godl/issues"
}
func (p *JSInterpProvider) SupportedTypes() []ChallengeType {
	return []ChallengeType{ChallengeTypeN, ChallengeTypeSig}
}
func (p *JSInterpProvider) IsAvailable() bool { return true }
func (p *JSInterpProvider) Close() error      { return nil }

var (
	reNFuncPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\.get\("n"\)\)&&\(b=([a-zA-Z0-9$]+)(?:\[(\d+)\])?\(b\)`),
		regexp.MustCompile(`\b([a-zA-Z0-9$]+)\s*=\s*function\([a-zA-Z0-9$]+\)\s*\{var\s+[a-zA-Z0-9$]+=[a-zA-Z0-9$]+\.split\(""\),`),
		regexp.MustCompile(`function\s+([a-zA-Z0-9$]+)\([a-zA-Z0-9$]+\)\s*\{var\s+[a-zA-Z0-9$]+=[a-zA-Z0-9$]+\.split\(""\),`),
	}
	reSigFuncPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\b[cs]\s*&&\s*[adf]\.set\([^,]+\s*,\s*encodeURIComponent\(([a-zA-Z0-9$]+)\(`),
		regexp.MustCompile(`\bm=([a-zA-Z0-9$]{2,})\(decodeURIComponent\(h\.s\)\)`),
		regexp.MustCompile(`function\s+([a-zA-Z0-9$]+)\([a-zA-Z0-9$]+\)\s*\{[a-zA-Z0-9$]+=[a-zA-Z0-9$]+\.split\(""\);`),
	}
)

// BulkSolve извлекает функции деобфускации из player.js и решает все запросы в пачке.
func (p *JSInterpProvider) BulkSolve(ctx context.Context, reqs []ChallengeRequest) []ProviderResponse {
	out := make([]ProviderResponse, len(reqs))
	playerCache := map[string]string{}

	for i, req := range reqs {
		out[i] = ProviderResponse{Request: req}
		if len(req.Input.Challenges) == 0 {
			out[i].Response = &ChallengeResponse{Type: req.Type, Results: map[string]string{}}
			continue
		}
		if p.FetchPlayer == nil {
			out[i].Error = &RejectedRequestError{
				Message:  "player fetcher is not configured",
				Expected: true,
			}
			continue
		}

		playerJS, cached := playerCache[req.Input.PlayerURL]
		if !cached {
			if p.Logger != nil {
				p.Logger.Trace("fetching player JS: " + req.Input.PlayerURL)
			}
			var err error
			playerJS, err = p.FetchPlayer(ctx, req.VideoID, req.Input.PlayerURL)
			if err != nil {
				out[i].Error = &ProviderError{
					Message:           "failed to fetch player JS",
					Expected:          true,
					BugReportLocation: p.BugReportLocation(),
					Cause:             err,
				}
				continue
			}
			playerCache[req.Input.PlayerURL] = playerJS
		}

		solved, err := solveWithJSInterp(playerJS, req.Type, req.Input.Challenges)
		if err != nil {
			out[i].Error = &ProviderError{
				Message:           err.Error(),
				Expected:          false,
				BugReportLocation: p.BugReportLocation(),
				Cause:             err,
			}
			continue
		}
		out[i].Response = &ChallengeResponse{
			Type:    req.Type,
			Results: solved,
		}
	}
	return out
}

func solveWithJSInterp(playerJS string, kind ChallengeType, challenges []string) (map[string]string, error) {
	funcName := findChallengeFunctionName(playerJS, kind)
	if funcName == "" {
		return nil, fmt.Errorf("could not locate %s challenge function in player JS", kind)
	}
	interp := jsinterp.New(playerJS)
	fn, err := interp.ExtractFunction(funcName)
	if err != nil {
		return nil, err
	}
	results := make(map[string]string, len(challenges))
	for _, ch := range challenges {
		val, err := interp.EvalFunction(fn, ch)
		if err != nil {
			return nil, fmt.Errorf("eval %s(%q): %w", funcName, ch, err)
		}
		results[ch] = fmt.Sprint(val)
	}
	return results, nil
}

func findChallengeFunctionName(playerJS string, kind ChallengeType) string {
	var patterns []*regexp.Regexp
	switch kind {
	case ChallengeTypeN:
		patterns = reNFuncPatterns
	case ChallengeTypeSig:
		patterns = reSigFuncPatterns
	}
	for _, re := range patterns {
		if m := re.FindStringSubmatch(playerJS); len(m) >= 2 && m[1] != "" {
			return m[1]
		}
	}
	return ""
}

// ExternalProvider делегирует решение JS-челленджей внешнему процессу (deno/node/bun/quickjs)
// с JSON-протоколом через stdin/stdout и конфигурацией через --extractor-args "youtubejsc-<name>:bin_path=...".
type ExternalProvider struct {
	ProviderName string
	ProviderVer  string
	DefaultBin   string
	Config       ConfigArgs
	FetchPlayer  PlayerFetcher
	Logger       Logger
}

func (p *ExternalProvider) Name() string {
	if p.ProviderName != "" {
		return p.ProviderName
	}
	return "external"
}

func (p *ExternalProvider) Version() string {
	if p.ProviderVer != "" {
		return p.ProviderVer
	}
	return "1.0.0"
}

func (p *ExternalProvider) BugReportLocation() string {
	return "https://github.com/godl/godl/issues"
}

func (p *ExternalProvider) SupportedTypes() []ChallengeType {
	return []ChallengeType{ChallengeTypeN, ChallengeTypeSig}
}

func (p *ExternalProvider) binPath() string {
	def := p.DefaultBin
	if def == "" {
		def = "deno"
	}
	vals := p.Config.Get(p.Name(), "bin_path", []string{def})
	if len(vals) > 0 && vals[0] != "" {
		return vals[0]
	}
	return def
}

func (p *ExternalProvider) IsAvailable() bool {
	bin := p.binPath()
	if bin == "" {
		return false
	}
	_, err := exec.LookPath(bin)
	return err == nil
}

func (p *ExternalProvider) Close() error { return nil }

type externalPayload struct {
	Type       ChallengeType `json:"type"`
	VideoID    string        `json:"video_id,omitempty"`
	PlayerURL  string        `json:"player_url"`
	PlayerJS   string        `json:"player_js,omitempty"`
	Challenges []string      `json:"challenges"`
}

// BulkSolve запускает внешний бинарник, передаёт JSON-запрос на stdin и читает {"results": {...}} из stdout.
func (p *ExternalProvider) BulkSolve(ctx context.Context, reqs []ChallengeRequest) []ProviderResponse {
	out := make([]ProviderResponse, len(reqs))
	bin := p.binPath()

	for i, req := range reqs {
		out[i] = ProviderResponse{Request: req}
		var playerJS string
		if p.FetchPlayer != nil && req.Input.PlayerURL != "" {
			js, err := p.FetchPlayer(ctx, req.VideoID, req.Input.PlayerURL)
			if err != nil {
				out[i].Error = &ProviderError{Message: "fetch player failed", Expected: true, Cause: err}
				continue
			}
			playerJS = js
		}
		payload, _ := json.Marshal(externalPayload{
			Type:       req.Type,
			VideoID:    req.VideoID,
			PlayerURL:  req.Input.PlayerURL,
			PlayerJS:   playerJS,
			Challenges: req.Input.Challenges,
		})
		if p.Logger != nil {
			p.Logger.Debug("executing external jsc provider: " + bin)
		}
		cmd := exec.CommandContext(ctx, bin)
		cmd.Stdin = bytes.NewReader(payload)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			var exitErr *exec.ExitError
			msg := fmt.Sprintf("external provider %s failed: %v", bin, err)
			if errors.As(err, &exitErr) && stderr.Len() > 0 {
				msg = fmt.Sprintf("%s (%s)", msg, strings.TrimSpace(stderr.String()))
			}
			out[i].Error = &ProviderError{Message: msg, Expected: false, Cause: err}
			continue
		}

		var parsed struct {
			Results map[string]string `json:"results"`
		}
		if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil || parsed.Results == nil {
			out[i].Error = &ProviderError{Message: "invalid JSON from external JSC provider", Expected: false, Cause: err}
			continue
		}
		out[i].Response = &ChallengeResponse{
			Type:    req.Type,
			Results: parsed.Results,
		}
	}
	return out
}
