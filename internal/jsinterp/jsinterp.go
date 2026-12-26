// Package jsinterp — 1-to-1 аналог yt_dlp/jsinterp.py:
// интерпретатор подмножества JavaScript на чистом Go для извлечения и выполнения
// функций деобфускации плееров (например, n-параметра и cipher-преобразований YouTube).
package jsinterp

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Interpreter хранит исходный JS-код и словарь предзагруженных объектов.
type Interpreter struct {
	Code    string
	Objects map[string]map[string]func(args []any) (any, error)
}

// Function представляет извлечённую из JS-кода функцию.
type Function struct {
	Name   string
	Params []string
	Body   string
}

// New создаёт новый JS-интерпретатор для переданного скрипта.
func New(code string) *Interpreter {
	return &Interpreter{
		Code:    code,
		Objects: map[string]map[string]func(args []any) (any, error){},
	}
}

// ExtractFunction находит JS-функцию по имени (function name(a,b){...} или var name=function(a,b){...}).
func (js *Interpreter) ExtractFunction(name string) (*Function, error) {
	escaped := regexp.QuoteMeta(name)
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?s)function\s+` + escaped + `\s*\(([^)]*)\)\s*\{`),
		regexp.MustCompile(`(?s)(?:var|let|const)?\s*` + escaped + `\s*=\s*function\s*\(([^)]*)\)\s*\{`),
	}

	var startIdx int
	var paramsRaw string
	found := false
	for _, re := range patterns {
		loc := re.FindStringSubmatchIndex(js.Code)
		if loc != nil {
			paramsRaw = js.Code[loc[2]:loc[3]]
			startIdx = loc[1] // сразу после '{'
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("jsinterp: функция %q не найдена", name)
	}

	body, err := extractBalancedBlock(js.Code, startIdx)
	if err != nil {
		return nil, fmt.Errorf("jsinterp: тело функции %q: %w", name, err)
	}

	var params []string
	for _, p := range strings.Split(paramsRaw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			params = append(params, p)
		}
	}
	return &Function{Name: name, Params: params, Body: body}, nil
}

// CallFunction извлекает и выполняет JS-функцию с переданными аргументами.
func (js *Interpreter) CallFunction(name string, args ...any) (any, error) {
	fn, err := js.ExtractFunction(name)
	if err != nil {
		return nil, err
	}
	return js.EvalFunction(fn, args...)
}

// EvalFunction исполняет тело JS-функции (операторы var/let/const, присваивания,
// строковые/массивные методы split/join/reverse/slice/splice/push/pop/shift/unshift, return).
func (js *Interpreter) EvalFunction(fn *Function, args ...any) (any, error) {
	env := map[string]any{}
	for i, p := range fn.Params {
		if i < len(args) {
			env[p] = args[i]
		} else {
			env[p] = nil
		}
	}

	stmts := splitStatements(fn.Body)
	for _, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if strings.HasPrefix(stmt, "return ") || stmt == "return" {
			expr := strings.TrimSpace(strings.TrimPrefix(stmt, "return"))
			if expr == "" {
				return nil, nil
			}
			return js.evalExpr(expr, env)
		}
		// Объявление var/let/const
		for _, kw := range []string{"var ", "let ", "const "} {
			if strings.HasPrefix(stmt, kw) {
				stmt = strings.TrimSpace(strings.TrimPrefix(stmt, kw))
				break
			}
		}
		if err := js.execStatement(stmt, env); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (js *Interpreter) execStatement(stmt string, env map[string]any) error {
	// Присваивание элемента массива: a[i] = expr
	if eq := findAssignOp(stmt); eq > 0 {
		lhs := strings.TrimSpace(stmt[:eq])
		rhs := strings.TrimSpace(stmt[eq+1:])
		val, err := js.evalExpr(rhs, env)
		if err != nil {
			return err
		}
		if lb := strings.IndexByte(lhs, '['); lb > 0 && strings.HasSuffix(lhs, "]") {
			arrName := strings.TrimSpace(lhs[:lb])
			idxExpr := lhs[lb+1 : len(lhs)-1]
			idxVal, err := js.evalExpr(idxExpr, env)
			if err != nil {
				return err
			}
			idx := toInt(idxVal)
			if arr, ok := env[arrName].([]any); ok && idx >= 0 && idx < len(arr) {
				arr[idx] = val
				env[arrName] = arr
				return nil
			}
			return fmt.Errorf("jsinterp: индекс %d вне границ массива %s", idx, arrName)
		}
		env[lhs] = val
		return nil
	}
	// Иначе вычисляем выражение ради побочных эффектов (например a.reverse(), a.splice(...))
	_, err := js.evalExpr(stmt, env)
	return err
}

func (js *Interpreter) evalExpr(expr string, env map[string]any) (any, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, nil
	}

	// Снятие внешних скобок
	if strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") && matchingParen(expr, 0) == len(expr)-1 {
		return js.evalExpr(expr[1:len(expr)-1], env)
	}

	// Строковый литерал
	if (strings.HasPrefix(expr, `"`) && strings.HasSuffix(expr, `"`)) ||
		(strings.HasPrefix(expr, `'`) && strings.HasSuffix(expr, `'`)) {
		if len(expr) >= 2 && !hasUnescapedQuoteInside(expr) {
			return expr[1 : len(expr)-1], nil
		}
	}

	// Числовой литерал
	if n, err := strconv.ParseInt(expr, 0, 64); err == nil {
		return n, nil
	}

	// Булевы / null
	switch expr {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null", "undefined":
		return nil, nil
	}

	// Массивный литерал [...]
	if strings.HasPrefix(expr, "[") && strings.HasSuffix(expr, "]") && matchingBracket(expr, 0) == len(expr)-1 {
		inner := strings.TrimSpace(expr[1 : len(expr)-1])
		if inner == "" {
			return []any{}, nil
		}
		parts := splitArgs(inner)
		arr := make([]any, 0, len(parts))
		for _, p := range parts {
			v, err := js.evalExpr(p, env)
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		return arr, nil
	}

	// Бинарные операторы (+, -, *, /, %) на верхнем уровне
	if pos, op := findTopLevelBinaryOp(expr); pos > 0 {
		left, err := js.evalExpr(expr[:pos], env)
		if err != nil {
			return nil, err
		}
		right, err := js.evalExpr(expr[pos+1:], env)
		if err != nil {
			return nil, err
		}
		return applyBinaryOp(op, left, right)
	}

	// Вызов метода obj.method(args)
	if dot, lp := findTopLevelMethodCall(expr); dot > 0 && lp > dot && strings.HasSuffix(expr, ")") {
		recvExpr := strings.TrimSpace(expr[:dot])
		method := strings.TrimSpace(expr[dot+1 : lp])
		argStr := strings.TrimSpace(expr[lp+1 : len(expr)-1])

		var callArgs []any
		if argStr != "" {
			for _, a := range splitArgs(argStr) {
				v, err := js.evalExpr(a, env)
				if err != nil {
					return nil, err
				}
				callArgs = append(callArgs, v)
			}
		}

		// Внешние зарегистрированные объекты (например obj.fn(a, b))
		if obj, ok := js.Objects[recvExpr]; ok {
			if fn, ok := obj[method]; ok {
				return fn(callArgs)
			}
		}

		recv, err := js.evalExpr(recvExpr, env)
		if err != nil {
			return nil, err
		}
		res, mutated, err := invokeBuiltinMethod(recv, method, callArgs)
		if err != nil {
			return nil, err
		}
		if mutated != nil {
			if _, exists := env[recvExpr]; exists {
				env[recvExpr] = mutated
			}
		}
		return res, nil
	}

	// Доступ к свойству .length
	if strings.HasSuffix(expr, ".length") {
		base, err := js.evalExpr(strings.TrimSuffix(expr, ".length"), env)
		if err != nil {
			return nil, err
		}
		switch v := base.(type) {
		case string:
			return int64(len(v)), nil
		case []any:
			return int64(len(v)), nil
		default:
			return int64(0), nil
		}
	}

	// Индексация arr[idx]
	if lb := findTopLevelLastIndex(expr, '['); lb > 0 && strings.HasSuffix(expr, "]") {
		base, err := js.evalExpr(expr[:lb], env)
		if err != nil {
			return nil, err
		}
		idxVal, err := js.evalExpr(expr[lb+1:len(expr)-1], env)
		if err != nil {
			return nil, err
		}
		idx := toInt(idxVal)
		switch v := base.(type) {
		case []any:
			if idx < 0 {
				idx = len(v) + idx
			}
			if idx >= 0 && idx < len(v) {
				return v[idx], nil
			}
			return nil, nil
		case string:
			r := []rune(v)
			if idx >= 0 && idx < len(r) {
				return string(r[idx]), nil
			}
			return nil, nil
		}
	}

	// Переменная в env
	if val, ok := env[expr]; ok {
		return val, nil
	}
	return nil, fmt.Errorf("jsinterp: не удалось вычислить выражение %q", expr)
}

func invokeBuiltinMethod(recv any, method string, args []any) (result any, mutated any, err error) {
	switch v := recv.(type) {
	case string:
		switch method {
		case "split":
			sep := ""
			if len(args) > 0 {
				sep = fmt.Sprint(args[0])
			}
			var out []any
			if sep == "" {
				for _, r := range v {
					out = append(out, string(r))
				}
			} else {
				for _, part := range strings.Split(v, sep) {
					out = append(out, part)
				}
			}
			return out, nil, nil
		case "slice":
			runes := []rune(v)
			start := 0
			end := len(runes)
			if len(args) >= 1 {
				start = normalizeIdx(toInt(args[0]), len(runes))
			}
			if len(args) >= 2 {
				end = normalizeIdx(toInt(args[1]), len(runes))
			}
			if start > end {
				return "", nil, nil
			}
			return string(runes[start:end]), nil, nil
		}
	case []any:
		switch method {
		case "join":
			sep := ","
			if len(args) > 0 {
				sep = fmt.Sprint(args[0])
			}
			parts := make([]string, len(v))
			for i, item := range v {
				parts[i] = fmt.Sprint(item)
			}
			return strings.Join(parts, sep), nil, nil
		case "reverse":
			for i, j := 0, len(v)-1; i < j; i, j = i+1, j-1 {
				v[i], v[j] = v[j], v[i]
			}
			return v, v, nil
		case "slice":
			start := 0
			end := len(v)
			if len(args) >= 1 {
				start = normalizeIdx(toInt(args[0]), len(v))
			}
			if len(args) >= 2 {
				end = normalizeIdx(toInt(args[1]), len(v))
			}
			if start > end {
				return []any{}, nil, nil
			}
			cp := make([]any, end-start)
			copy(cp, v[start:end])
			return cp, nil, nil
		case "splice":
			start := 0
			if len(args) >= 1 {
				start = normalizeIdx(toInt(args[0]), len(v))
			}
			delCount := len(v) - start
			if len(args) >= 2 {
				delCount = toInt(args[1])
				if delCount < 0 {
					delCount = 0
				}
				if start+delCount > len(v) {
					delCount = len(v) - start
				}
			}
			removed := make([]any, delCount)
			copy(removed, v[start:start+delCount])
			var insert []any
			if len(args) > 2 {
				insert = args[2:]
			}
			next := make([]any, 0, len(v)-delCount+len(insert))
			next = append(next, v[:start]...)
			next = append(next, insert...)
			next = append(next, v[start+delCount:]...)
			return removed, next, nil
		case "push":
			next := append(v, args...)
			return int64(len(next)), next, nil
		case "pop":
			if len(v) == 0 {
				return nil, v, nil
			}
			last := v[len(v)-1]
			return last, v[:len(v)-1], nil
		case "unshift":
			next := append(append([]any(nil), args...), v...)
			return int64(len(next)), next, nil
		case "shift":
			if len(v) == 0 {
				return nil, v, nil
			}
			first := v[0]
			return first, v[1:], nil
		}
	}
	return nil, nil, fmt.Errorf("jsinterp: неподдерживаемый метод %q", method)
}

func applyBinaryOp(op byte, left, right any) (any, error) {
	if op == '+' {
		if ls, ok := left.(string); ok {
			return ls + fmt.Sprint(right), nil
		}
		if rs, ok := right.(string); ok {
			return fmt.Sprint(left) + rs, nil
		}
	}
	a, b := toInt64(left), toInt64(right)
	switch op {
	case '+':
		return a + b, nil
	case '-':
		return a - b, nil
	case '*':
		return a * b, nil
	case '/':
		if b == 0 {
			return int64(0), nil
		}
		return a / b, nil
	case '%':
		if b == 0 {
			return int64(0), nil
		}
		return a % b, nil
	default:
		return nil, fmt.Errorf("jsinterp: неизвестный оператор %c", op)
	}
}

func normalizeIdx(idx, length int) int {
	if idx < 0 {
		idx = length + idx
	}
	if idx < 0 {
		return 0
	}
	if idx > length {
		return length
	}
	return idx
}

func toInt(v any) int { return int(toInt64(v)) }

func toInt64(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case float64:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	default:
		return 0
	}
}

func extractBalancedBlock(s string, start int) (string, error) {
	depth := 1
	inQuote := byte(0)
	for i := start; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			if c == '\\' {
				i++
				continue
			}
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start:i], nil
			}
		}
	}
	return "", fmt.Errorf("незакрытая скобка '{'")
}

func splitStatements(body string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	inQuote := byte(0)
	for i := 0; i < len(body); i++ {
		c := body[i]
		if inQuote != 0 {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(body) {
				i++
				cur.WriteByte(body[i])
				continue
			}
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
			cur.WriteByte(c)
		case '(', '[', '{':
			depth++
			cur.WriteByte(c)
		case ')', ']', '}':
			depth--
			cur.WriteByte(c)
		case ';', '\n':
			if depth == 0 {
				if s := strings.TrimSpace(cur.String()); s != "" {
					out = append(out, s)
				}
				cur.Reset()
			} else {
				cur.WriteByte(c)
			}
		default:
			cur.WriteByte(c)
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out
}

func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	inQuote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
				continue
			}
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
			cur.WriteByte(c)
		case '(', '[', '{':
			depth++
			cur.WriteByte(c)
		case ')', ']', '}':
			depth--
			cur.WriteByte(c)
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(cur.String()))
				cur.Reset()
			} else {
				cur.WriteByte(c)
			}
		default:
			cur.WriteByte(c)
		}
	}
	if strings.TrimSpace(cur.String()) != "" {
		out = append(out, strings.TrimSpace(cur.String()))
	}
	return out
}

func findAssignOp(s string) int {
	depth := 0
	inQuote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			if c == '\\' {
				i++
			} else if c == inQuote {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '=':
			if depth == 0 {
				prev := byte(0)
				next := byte(0)
				if i > 0 {
					prev = s[i-1]
				}
				if i+1 < len(s) {
					next = s[i+1]
				}
				if prev != '=' && prev != '!' && prev != '<' && prev != '>' && next != '=' {
					return i
				}
			}
		}
	}
	return -1
}

func findTopLevelBinaryOp(s string) (int, byte) {
	// Сначала ищем + и -, затем *, /, % (слева направо с конца для левоассоциативности).
	for _, ops := range []string{"+-", "*/%"} {
		depth := 0
		inQuote := byte(0)
		for i := len(s) - 1; i > 0; i-- {
			c := s[i]
			if inQuote != 0 {
				if c == inQuote && (i == 0 || s[i-1] != '\\') {
					inQuote = 0
				}
				continue
			}
			switch c {
			case '"', '\'':
				inQuote = c
			case ')', ']', '}':
				depth++
			case '(', '[', '{':
				depth--
			default:
				if depth == 0 && strings.IndexByte(ops, c) >= 0 {
					return i, c
				}
			}
		}
	}
	return -1, 0
}

func findTopLevelMethodCall(s string) (dot int, lp int) {
	if !strings.HasSuffix(s, ")") {
		return -1, -1
	}
	depth := 0
	inQuote := byte(0)
	openIdx := -1
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if inQuote != 0 {
			if c == inQuote && (i == 0 || s[i-1] != '\\') {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case ')':
			depth++
		case '(':
			depth--
			if depth == 0 {
				openIdx = i
			}
		}
		if openIdx >= 0 {
			break
		}
	}
	if openIdx <= 0 {
		return -1, -1
	}
	for i := openIdx - 1; i >= 0; i-- {
		if s[i] == '.' {
			return i, openIdx
		}
		if !((s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= '0' && s[i] <= '9') || s[i] == '_' || s[i] == '$') {
			return -1, -1
		}
	}
	return -1, -1
}

func findTopLevelLastIndex(s string, target byte) int {
	depth := 0
	inQuote := byte(0)
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if inQuote != 0 {
			if c == inQuote && (i == 0 || s[i-1] != '\\') {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case ')', ']', '}':
			depth++
		case '(', '[', '{':
			if c == target && depth == 1 {
				return i
			}
			depth--
		}
	}
	return -1
}

func matchingParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		if s[i] == '(' {
			depth++
		} else if s[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func matchingBracket(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func hasUnescapedQuoteInside(s string) bool {
	q := s[0]
	for i := 1; i < len(s)-1; i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == q {
			return true
		}
	}
	return false
}
