// Package builtin — 1-to-1 реализация yt_dlp/extractor/youtube/jsc/_builtin/{ejs,deno,bun,node,quickjs}.py:
// базовый провайдер EJSBaseJCP и встроенные адаптеры рантаймов DenoJCP, BunJCP, NodeJCP, QuickJSJCP.
package builtin

import (
	"crypto/sha512"
	"encoding/hex"
	"fmt"

	"github.com/godl/godl/internal/extractor/youtube/jsc"
	"github.com/godl/godl/internal/extractor/youtube/jsc/builtin/vendor"
)

// ScriptType — тип скрипта решателя (аналог ScriptType из ejs.py).
type ScriptType string

const (
	ScriptTypeLib  ScriptType = "lib"
	ScriptTypeCore ScriptType = "core"
)

// ScriptVariant — вариант сборки скрипта (minified / unminified / deno / bun).
type ScriptVariant string

const (
	ScriptVariantMinified   ScriptVariant = "minified"
	ScriptVariantUnminified ScriptVariant = "unminified"
	ScriptVariantDeno       ScriptVariant = "deno"
	ScriptVariantBun        ScriptVariant = "bun"
)

// ScriptSource — источник загрузки скрипта решателя.
type ScriptSource string

const (
	ScriptSourcePyPackage ScriptSource = "pypackage"
	ScriptSourceCache     ScriptSource = "cache"
	ScriptSourceWeb       ScriptSource = "web"
	ScriptSourceBuiltin   ScriptSource = "builtin"
)

// Script описывает загруженный JS-скрипт решателя и его метаданные.
type Script struct {
	Type    ScriptType
	Variant ScriptVariant
	Source  ScriptSource
	Version string
	Code    string
}

// SkippedComponent фиксирует пропущенный источник скрипта при резолвинге EJS.
type SkippedComponent struct {
	Source ScriptSource
	Reason string
}

// VerifyScriptHash проверяет SHA-512 контрольную сумму скрипта по vendor.HASHES.
func VerifyScriptHash(filename string, code []byte) error {
	want, ok := vendor.HASHES[filename]
	if !ok {
		return fmt.Errorf("ejs: неизвестный скрипт %q", filename)
	}
	sum := sha512.Sum512(code)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return fmt.Errorf("ejs: несовпадение SHA-512 для %s", filename)
	}
	return nil
}

// EJSBaseJCP — базовый провайдер External JS Solver (1-to-1 с EJSBaseJCP из ejs.py).
type EJSBaseJCP struct {
	jsc.ExternalProvider
	RuntimeName string
	MinVersion  string
	LibVariant  ScriptVariant
}

// Version возвращает версию vendor-решателя.
func (e *EJSBaseJCP) Version() string {
	if e.ProviderVer != "" {
		return e.ProviderVer
	}
	return vendor.VERSION
}
