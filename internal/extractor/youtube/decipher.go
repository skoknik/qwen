package youtube

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// decipherOp — элементарная операция над массивом символов подписи YouTube
// (аналог _parse_sig_js / NewPipe SignatureDescrambler).
type decipherOpKind int

const (
	opReverse decipherOpKind = iota
	opSplice
	opSwap
)

type decipherOp struct {
	kind decipherOpKind
	arg  int
}

// Decipherer хранит разобранную последовательность операций расшифровки
// из конкретного player base.js YouTube.
type Decipherer struct {
	ops []decipherOp
}

var (
	rePlayerJSURL = regexp.MustCompile(`(?:"jsUrl"|src)\s*[:=]\s*"((?:https://www\.youtube\.com)?/s/player/[A-Za-z0-9_-]+/[^"]+\.js)"`)

	// Поиск имени главной функции расшифровки подписи в base.js.
	reSigFuncName = []*regexp.Regexp{
		regexp.MustCompile(`\b[cs]\s*&&\s*[adf]\.set\([^,]+\s*,\s*encodeURIComponent\(([a-zA-Z0-9$]+)\(`),
		regexp.MustCompile(`\b[a-zA-Z0-9]+\s*&&\s*[a-zA-Z0-9]+\.set\([^,]+\s*,\s*encodeURIComponent\(([a-zA-Z0-9$]+)\(`),
		regexp.MustCompile(`\bm=([a-zA-Z0-9$]{2,})\(decodeURIComponent\(h\.s\)\)`),
		regexp.MustCompile(`([a-zA-Z0-9$]+)\s*=\s*function\(\s*a\s*\)\s*\{\s*a\s*=\s*a\.split\(\s*""\s*\)`),
	}
)

// ExtractPlayerJSURL находит ссылку на скрипт плеера base.js на странице watch.
func ExtractPlayerJSURL(watchHTML string) (string, error) {
	m := rePlayerJSURL.FindStringSubmatch(watchHTML)
	if m == nil {
		return "", fmt.Errorf("URL player base.js не найден на странице")
	}
	u := strings.ReplaceAll(m[1], `\/`, `/`)
	if strings.HasPrefix(u, "/") {
		return "https://www.youtube.com" + u, nil
	}
	return u, nil
}

// ParseDecipherer извлекает алгоритм расшифровки подписи из исходника player base.js.
func ParseDecipherer(playerJS string) (*Decipherer, error) {
	funcName := findSigFuncName(playerJS)
	if funcName == "" {
		return nil, fmt.Errorf("функция расшифровки подписи не найдена в player JS")
	}

	funcBody, err := extractFuncBody(playerJS, funcName)
	if err != nil {
		return nil, err
	}

	// Находим имя вспомогательного объекта вида `xy.ab(a,12);`
	reHelperCall := regexp.MustCompile(`([a-zA-Z0-9$_]+)\.([a-zA-Z0-9$_]+)\(\w+,(\d+)\)`)
	matches := reHelperCall.FindAllStringSubmatch(funcBody, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("вызовы операций расшифровки не найдены в теле %s", funcName)
	}

	helperObjName := matches[0][1]
	methodKinds, err := parseHelperObject(playerJS, helperObjName)
	if err != nil {
		return nil, err
	}

	var ops []decipherOp
	for _, m := range matches {
		if m[1] != helperObjName {
			continue
		}
		kind, ok := methodKinds[m[2]]
		if !ok {
			return nil, fmt.Errorf("неизвестная операция %s.%s", m[1], m[2])
		}
		arg, _ := strconv.Atoi(m[3])
		ops = append(ops, decipherOp{kind: kind, arg: arg})
	}
	if len(ops) == 0 {
		return nil, fmt.Errorf("пустая цепочка операций расшифровки")
	}
	return &Decipherer{ops: ops}, nil
}

// Decipher применяет цепочку операций (reverse / splice / swap) к зашифрованной подписи.
func (d *Decipherer) Decipher(sig string) string {
	chars := []rune(sig)
	for _, op := range d.ops {
		switch op.kind {
		case opReverse:
			for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
				chars[i], chars[j] = chars[j], chars[i]
			}
		case opSplice:
			if op.arg >= 0 && op.arg <= len(chars) {
				chars = chars[op.arg:]
			}
		case opSwap:
			if len(chars) > 0 {
				idx := op.arg % len(chars)
				chars[0], chars[idx] = chars[idx], chars[0]
			}
		}
	}
	return string(chars)
}

// DecipherCipherURL разбирает query-строку signatureCipher (s, sp, url),
// расшифровывает подпись и возвращает готовый прямой URL потока.
func (d *Decipherer) DecipherCipherURL(cipher string) (string, error) {
	vals, err := url.ParseQuery(cipher)
	if err != nil {
		return "", fmt.Errorf("разбор signatureCipher: %w", err)
	}
	rawURL := vals.Get("url")
	sig := vals.Get("s")
	sp := vals.Get("sp")
	if rawURL == "" {
		return "", fmt.Errorf("signatureCipher не содержит url")
	}
	if sp == "" {
		sp = "signature"
	}
	if sig == "" {
		return rawURL, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set(sp, d.Decipher(sig))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func findSigFuncName(js string) string {
	for _, re := range reSigFuncName {
		if m := re.FindStringSubmatch(js); m != nil && m[1] != "" {
			return m[1]
		}
	}
	return ""
}

func extractFuncBody(js, name string) (string, error) {
	quoted := regexp.QuoteMeta(name)
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?:function\s+` + quoted + `|(?:var\s+|const\s+|let\s+|,\s*|;\s*)` + quoted + `\s*=\s*function)\(\w+\)\{([^}]+)\}`),
	}
	for _, re := range patterns {
		if m := re.FindStringSubmatch(js); m != nil {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("тело функции %q не найдено в player JS", name)
}

func parseHelperObject(js, objName string) (map[string]decipherOpKind, error) {
	quoted := regexp.QuoteMeta(objName)
	reObj := regexp.MustCompile(`var\s+` + quoted + `\s*=\s*\{([\s\S]*?)\};`)
	m := reObj.FindStringSubmatch(js)
	if m == nil {
		return nil, fmt.Errorf("вспомогательный объект %q не найден", objName)
	}
	body := m[1]
	reMethod := regexp.MustCompile(`([a-zA-Z0-9$_]+)\s*:\s*function\([^)]*\)\{([^}]*)\}`)
	out := map[string]decipherOpKind{}
	for _, mm := range reMethod.FindAllStringSubmatch(body, -1) {
		mName, mBody := mm[1], mm[2]
		switch {
		case strings.Contains(mBody, "reverse"):
			out[mName] = opReverse
		case strings.Contains(mBody, "splice"):
			out[mName] = opSplice
		case strings.Contains(mBody, "length"):
			out[mName] = opSwap
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("методы вспомогательного объекта %q не распознаны", objName)
	}
	return out, nil
}
