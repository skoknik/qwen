// 1-to-1 реализация yt_dlp/utils/_jsruntime.py:
// JsRuntimeInfo, JsRuntime, DenoJsRuntime, BunJsRuntime, NodeJsRuntime, QuickJsRuntime,
// FindExe, DetermineRuntimePath.
package utils

import (
	"bytes"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// JsRuntimeInfo хранит метаданные обнаруженного JS-рантайма (имя, путь, версия, поддерживаемость).
type JsRuntimeInfo struct {
	Name          string
	Path          string
	Version       string
	VersionTuple  []int
	Supported     bool
	Unsupported   bool
}

// JsRuntime — базовый интерфейс внешнего JS-рантайма (аналог class JsRuntime).
type JsRuntime interface {
	Name() string
	MinSupportedVersion() []int
	Info() *JsRuntimeInfo
}

var reSemver = regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)

// FindExe ищет исполняемый файл в PATH (аналог _find_exe).
func FindExe(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

// DetermineRuntimePath возвращает явный путь path, если задан, иначе ищет defaultExe в PATH
// (аналог _determine_runtime_path).
func DetermineRuntimePath(path, defaultExe string) string {
	if strings.TrimSpace(path) != "" {
		return strings.TrimSpace(path)
	}
	return FindExe(defaultExe)
}

func probeRuntimeInfo(name, customPath, defaultExe string, versionArgs []string, minVer []int) *JsRuntimeInfo {
	exe := DetermineRuntimePath(customPath, defaultExe)
	if exe == "" {
		return nil
	}
	info := &JsRuntimeInfo{
		Name: name,
		Path: exe,
	}
	out, err := exec.Command(exe, versionArgs...).CombinedOutput()
	if err != nil {
		info.Unsupported = true
		return info
	}
	verStr := strings.TrimSpace(string(bytes.TrimSpace(out)))
	if m := reSemver.FindStringSubmatch(verStr); len(m) >= 3 {
		info.Version = m[0]
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		c := 0
		if len(m) >= 4 && m[3] != "" {
			c, _ = strconv.Atoi(m[3])
		}
		info.VersionTuple = []int{a, b, c}
		info.Supported = compareVersionTuples(info.VersionTuple, minVer) >= 0
		info.Unsupported = !info.Supported
	}
	return info
}

func compareVersionTuples(a, b []int) int {
	n := max(len(a), len(b))
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(a) {
			va = a[i]
		}
		if i < len(b) {
			vb = b[i]
		}
		if va != vb {
			if va < vb {
				return -1
			}
			return 1
		}
	}
	return 0
}

// DenoJsRuntime — 1-to-1 аналог DenoJsRuntime из _jsruntime.py (min version 2.0.0).
type DenoJsRuntime struct{ Path string }

func (*DenoJsRuntime) Name() string               { return "deno" }
func (*DenoJsRuntime) MinSupportedVersion() []int { return []int{2, 0, 0} }
func (r *DenoJsRuntime) Info() *JsRuntimeInfo {
	return probeRuntimeInfo(r.Name(), r.Path, "deno", []string{"--version"}, r.MinSupportedVersion())
}

// BunJsRuntime — 1-to-1 аналог BunJsRuntime из _jsruntime.py (min version 1.0.31).
type BunJsRuntime struct{ Path string }

func (*BunJsRuntime) Name() string               { return "bun" }
func (*BunJsRuntime) MinSupportedVersion() []int { return []int{1, 0, 31} }
func (r *BunJsRuntime) Info() *JsRuntimeInfo {
	return probeRuntimeInfo(r.Name(), r.Path, "bun", []string{"--version"}, r.MinSupportedVersion())
}

// NodeJsRuntime — 1-to-1 аналог NodeJsRuntime из _jsruntime.py (min version 20.0.0).
type NodeJsRuntime struct{ Path string }

func (*NodeJsRuntime) Name() string               { return "node" }
func (*NodeJsRuntime) MinSupportedVersion() []int { return []int{20, 0, 0} }
func (r *NodeJsRuntime) Info() *JsRuntimeInfo {
	return probeRuntimeInfo(r.Name(), r.Path, "node", []string{"--version"}, r.MinSupportedVersion())
}

// QuickJsRuntime — 1-to-1 аналог QuickJsRuntime из _jsruntime.py.
type QuickJsRuntime struct{ Path string }

func (*QuickJsRuntime) Name() string               { return "quickjs" }
func (*QuickJsRuntime) MinSupportedVersion() []int { return []int{2023, 12, 9} }
func (r *QuickJsRuntime) Info() *JsRuntimeInfo {
	return probeRuntimeInfo(r.Name(), r.Path, "qjs", []string{"--help"}, r.MinSupportedVersion())
}
