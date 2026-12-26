package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
)

// MatchFilter — скомпилированное выражение --match-filter из yt-dlp.
//
// Поддерживает:
//   - логические связки "&" (И) и "|" (ИЛИ);
//   - унарные проверки наличия/истинности: "field", "!field";
//   - бинарные операторы: "=", "!=", "<", "<=", ">", ">=", "^=", "$=", "*=", "~=" (regex);
//   - опциональный суффикс "?" (например "duration<?600"), разрешающий пропуск при отсутствии поля;
//   - кавычки для строковых значений ('...' / "...") и числовые суффиксы (K/M/G, s/m/h).
type MatchFilter struct {
	Raw      string
	orGroups [][]filterClause
}

type filterClause struct {
	field    string
	op       string // "", "!", "=", "!=", "<", "<=", ">", ">=", "^=", "$=", "*=", "~="
	value    string
	optional bool // суффикс "?"
	regex    *regexp.Regexp
}

var reClauseOp = regexp.MustCompile(`^([a-zA-Z0-9_]+)\s*(<=|>=|!=|\^=|\$=|\*=|~=|=|<|>)(\??)\s*(.*)$`)

// CompileMatchFilter разбирает выражение --match-filter в MatchFilter.
func CompileMatchFilter(expr string) (*MatchFilter, error) {
	trimmed := strings.TrimSpace(expr)
	if trimmed == "" {
		return &MatchFilter{Raw: ""}, nil
	}
	mf := &MatchFilter{Raw: trimmed}
	orParts := splitOutsideQuotes(trimmed, '|')
	for _, grp := range orParts {
		grp = strings.TrimSpace(grp)
		if grp == "" {
			return nil, fmt.Errorf("match-filter: пустая группа в %q", expr)
		}
		andParts := splitOutsideQuotes(grp, '&')
		var clauses []filterClause
		for _, rawClause := range andParts {
			c, err := parseFilterClause(strings.TrimSpace(rawClause))
			if err != nil {
				return nil, err
			}
			clauses = append(clauses, c)
		}
		mf.orGroups = append(mf.orGroups, clauses)
	}
	return mf, nil
}

func parseFilterClause(s string) (filterClause, error) {
	if s == "" {
		return filterClause{}, fmt.Errorf("match-filter: пустое условие")
	}
	if m := reClauseOp.FindStringSubmatch(s); m != nil {
		val := unquoteFilterValue(strings.TrimSpace(m[4]))
		c := filterClause{
			field:    strings.ToLower(m[1]),
			op:       m[2],
			optional: m[3] == "?",
			value:    val,
		}
		if c.op == "~=" {
			re, err := regexp.Compile(val)
			if err != nil {
				return filterClause{}, fmt.Errorf("match-filter: неверный regex %q: %w", val, err)
			}
			c.regex = re
		}
		return c, nil
	}
	if strings.HasPrefix(s, "!") {
		f := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s, "!")))
		if f == "" {
			return filterClause{}, fmt.Errorf("match-filter: неверное отрицание %q", s)
		}
		return filterClause{field: f, op: "!"}, nil
	}
	return filterClause{field: strings.ToLower(s), op: ""}, nil
}

// Match проверяет, удовлетворяет ли info фильтру. Возвращает (true, "") при совпадении
// или (false, причина) при отклонении.
func (mf *MatchFilter) Match(info *model.VideoInfo) (bool, string) {
	if mf == nil || len(mf.orGroups) == 0 {
		return true, ""
	}
	var lastReason string
	for _, andClauses := range mf.orGroups {
		allOK := true
		for _, c := range andClauses {
			if ok, reason := evalFilterClause(c, info); !ok {
				allOK = false
				lastReason = reason
				break
			}
		}
		if allOK {
			return true, ""
		}
	}
	return false, lastReason
}

func evalFilterClause(c filterClause, info *model.VideoInfo) (bool, string) {
	rawVal, present := lookupInfoField(info, c.field)

	switch c.op {
	case "":
		if isTruthy(rawVal, present) {
			return true, ""
		}
		return false, fmt.Sprintf("поле %s не задано или ложно", c.field)
	case "!":
		if !isTruthy(rawVal, present) {
			return true, ""
		}
		return false, fmt.Sprintf("поле %s истинно (ожидалось !%s)", c.field, c.field)
	}

	if !present {
		if c.optional {
			return true, ""
		}
		return false, fmt.Sprintf("поле %s отсутствует", c.field)
	}

	strVal := fmt.Sprint(rawVal)
	switch c.op {
	case "=", "!=":
		eq := strings.EqualFold(strVal, c.value)
		if !eq {
			if n1, ok1 := toFloat(rawVal); ok1 {
				if n2, ok2 := parseFilterNumber(c.value); ok2 {
					eq = n1 == n2
				}
			}
		}
		if c.op == "=" && eq {
			return true, ""
		}
		if c.op == "!=" && !eq {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%q не удовлетворяет %s%s", c.field, strVal, c.op, c.value)

	case "<", "<=", ">", ">=":
		n1, ok1 := toFloat(rawVal)
		n2, ok2 := parseFilterNumber(c.value)
		if !ok1 || !ok2 {
			// Лексикографическое сравнение (например upload_date >= 20240101)
			cmp := strings.Compare(strVal, c.value)
			if compareByOp(float64(cmp), 0, c.op) {
				return true, ""
			}
			return false, fmt.Sprintf("%s=%q не удовлетворяет %s%s", c.field, strVal, c.op, c.value)
		}
		if compareByOp(n1, n2, c.op) {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%v не удовлетворяет %s%s", c.field, n1, c.op, c.value)

	case "^=":
		if strings.HasPrefix(strings.ToLower(strVal), strings.ToLower(c.value)) {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%q не начинается с %q", c.field, strVal, c.value)
	case "$=":
		if strings.HasSuffix(strings.ToLower(strVal), strings.ToLower(c.value)) {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%q не заканчивается на %q", c.field, strVal, c.value)
	case "*=":
		if strings.Contains(strings.ToLower(strVal), strings.ToLower(c.value)) {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%q не содержит %q", c.field, strVal, c.value)
	case "~=":
		if c.regex != nil && c.regex.MatchString(strVal) {
			return true, ""
		}
		return false, fmt.Sprintf("%s=%q не соответствует /%s/", c.field, strVal, c.value)
	}
	return false, fmt.Sprintf("неизвестный оператор %q", c.op)
}

func compareByOp(a, b float64, op string) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	default:
		return false
	}
}

func lookupInfoField(info *model.VideoInfo, field string) (any, bool) {
	if info == nil {
		return nil, false
	}
	switch field {
	case "id":
		return info.ID, info.ID != ""
	case "title":
		return info.Title, info.Title != ""
	case "url", "webpage_url":
		u := info.URL
		if u == "" {
			u = info.WebpageURL
		}
		return u, u != ""
	case "extractor":
		return info.Extractor, info.Extractor != ""
	case "duration":
		return info.Duration, info.Duration > 0
	case "uploader", "channel":
		return info.Uploader, info.Uploader != ""
	case "uploader_id", "channel_id":
		return info.UploaderID, info.UploaderID != ""
	case "upload_date":
		return info.UploadDate, info.UploadDate != ""
	case "view_count":
		return info.ViewCount, info.ViewCount > 0
	case "like_count":
		return info.LikeCount, info.LikeCount > 0
	case "age_limit":
		return info.AgeLimit, true
	case "is_live":
		return info.IsLive, true
	case "description":
		return info.Description, info.Description != ""
	case "series":
		return info.Series, info.Series != ""
	case "artist":
		return info.Artist, info.Artist != ""
	case "track":
		return info.Track, info.Track != ""
	case "album":
		return info.Album, info.Album != ""
	case "playlist":
		return info.Playlist, info.Playlist != ""
	case "playlist_id":
		return info.PlaylistID, info.PlaylistID != ""
	case "playlist_index":
		return info.PlaylistIndex, info.PlaylistIndex > 0
	default:
		if info.AdditionalData != nil {
			if v, ok := info.AdditionalData[field]; ok {
				return v, v != nil
			}
		}
		return nil, false
	}
}

func isTruthy(val any, present bool) bool {
	if !present || val == nil {
		return false
	}
	switch x := val.(type) {
	case bool:
		return x
	case string:
		return x != ""
	case int:
		return x != 0
	case int64:
		return x != 0
	case float64:
		return x != 0
	default:
		return true
	}
}

func toFloat(val any) (float64, bool) {
	switch x := val.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func parseFilterNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, true
	}
	low := strings.ToLower(s)
	if len(low) >= 2 {
		numPart := low[:len(low)-1]
		if f, err := strconv.ParseFloat(numPart, 64); err == nil {
			switch low[len(low)-1] {
			case 's':
				return f, true
			case 'm':
				return f * 60, true
			case 'h':
				return f * 3600, true
			case 'k':
				return f * 1000, true
			}
		}
	}
	if n, err := ParseByteSize(s); err == nil && n > 0 {
		return float64(n), true
	}
	return 0, false
}

func unquoteFilterValue(s string) string {
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func splitOutsideQuotes(s string, sep byte) []string {
	var parts []string
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote && (i == 0 || s[i-1] != '\\') {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == sep {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}
