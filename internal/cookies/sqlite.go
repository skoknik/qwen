package cookies

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
)

const sqliteHeaderMagic = "SQLite format 3\x00"

// SQLiteRow представляет одну строку таблицы SQLite с отображением имя_колонки -> значение.
type SQLiteRow map[string]any

// SQLiteDB — минималистичный pure-Go ридер файлов SQLite 3 (без CGO и внешних драйверов),
// предназначенный для чтения таблиц cookies (Firefox moz_cookies и Chromium cookies).
type SQLiteDB struct {
	data     []byte
	pageSize int
}

// OpenSQLiteBytes открывает SQLite 3 базу данных из среза байтов.
func OpenSQLiteBytes(data []byte) (*SQLiteDB, error) {
	if len(data) < 100 {
		return nil, errors.New("sqlite: файл короче 100-байтного заголовка")
	}
	if !bytes.Equal(data[:16], []byte(sqliteHeaderMagic)) {
		return nil, errors.New("sqlite: неверная сигнатура SQLite format 3")
	}
	ps := int(binary.BigEndian.Uint16(data[16:18]))
	if ps == 1 {
		ps = 65536
	}
	if ps < 512 || (ps&(ps-1)) != 0 {
		return nil, fmt.Errorf("sqlite: некорректный размер страницы %d", ps)
	}
	return &SQLiteDB{data: data, pageSize: ps}, nil
}

// OpenSQLiteFile читает файл SQLite 3 целиком в память для безопасного read-only парсинга.
func OpenSQLiteFile(path string) (*SQLiteDB, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return OpenSQLiteBytes(raw)
}

// ReadTable находит таблицу tableName в sqlite_master (страница 1), извлекает имена колонок
// из SQL-определения CREATE TABLE и декодирует все строки из B-tree страниц таблицы.
func (db *SQLiteDB) ReadTable(tableName string) ([]SQLiteRow, error) {
	masterRows, err := db.readBTreeRows(1)
	if err != nil {
		return nil, fmt.Errorf("sqlite: чтение sqlite_master: %w", err)
	}

	var rootPage int
	var createSQL string
	for _, r := range masterRows {
		if len(r) < 5 {
			continue
		}
		typ, _ := r[0].(string)
		name, _ := r[1].(string)
		if strings.EqualFold(typ, "table") && strings.EqualFold(name, tableName) {
			rootPage = int(asInt64(r[3]))
			createSQL, _ = r[4].(string)
			break
		}
	}
	if rootPage <= 0 {
		return nil, fmt.Errorf("sqlite: таблица %q не найдена", tableName)
	}

	cols := parseCreateTableColumns(createSQL)
	rawRows, err := db.readBTreeRows(rootPage)
	if err != nil {
		return nil, fmt.Errorf("sqlite: чтение таблицы %q (root=%d): %w", tableName, rootPage, err)
	}

	out := make([]SQLiteRow, 0, len(rawRows))
	for _, vals := range rawRows {
		row := make(SQLiteRow, len(vals))
		for i, v := range vals {
			if i < len(cols) && cols[i] != "" {
				row[cols[i]] = v
			} else {
				row[fmt.Sprintf("col_%d", i)] = v
			}
		}
		out = append(out, row)
	}
	return out, nil
}

func (db *SQLiteDB) pageBytes(pageNum int) ([]byte, error) {
	if pageNum < 1 {
		return nil, fmt.Errorf("sqlite: неверный номер страницы %d", pageNum)
	}
	start := (pageNum - 1) * db.pageSize
	end := start + db.pageSize
	if start >= len(db.data) {
		return nil, fmt.Errorf("sqlite: страница %d выходит за пределы файла", pageNum)
	}
	if end > len(db.data) {
		end = len(db.data)
	}
	return db.data[start:end], nil
}

func (db *SQLiteDB) readBTreeRows(pageNum int) ([][]any, error) {
	return db.readBTreeRowsVisited(pageNum, map[int]bool{})
}

func (db *SQLiteDB) readBTreeRowsVisited(pageNum int, visited map[int]bool) ([][]any, error) {
	if visited[pageNum] {
		return nil, nil
	}
	visited[pageNum] = true

	page, err := db.pageBytes(pageNum)
	if err != nil {
		return nil, err
	}
	hdrOff := 0
	if pageNum == 1 {
		hdrOff = 100
	}
	if hdrOff+8 > len(page) {
		return nil, errors.New("sqlite: усечённый заголовок B-tree страницы")
	}

	pageType := page[hdrOff]
	cellCount := int(binary.BigEndian.Uint16(page[hdrOff+3 : hdrOff+5]))

	switch pageType {
	case 0x0d: // Table B-Tree Leaf Page
		ptrBase := hdrOff + 8
		var rows [][]any
		for i := 0; i < cellCount; i++ {
			if ptrBase+2*i+2 > len(page) {
				break
			}
			cellOff := int(binary.BigEndian.Uint16(page[ptrBase+2*i : ptrBase+2*i+2]))
			if cellOff >= len(page) {
				continue
			}
			payloadLen, n1 := readSQLiteVarint(page[cellOff:])
			_, n2 := readSQLiteVarint(page[cellOff+n1:])
			recStart := cellOff + n1 + n2
			if recStart >= len(page) {
				continue
			}
			recEnd := recStart + int(payloadLen)
			if recEnd > len(page) {
				recEnd = len(page)
			}
			vals, err := decodeSQLiteRecord(page[recStart:recEnd])
			if err == nil {
				rows = append(rows, vals)
			}
		}
		return rows, nil

	case 0x05: // Table B-Tree Interior Page
		if hdrOff+12 > len(page) {
			return nil, errors.New("sqlite: усечённый заголовок interior-страницы")
		}
		rightChild := int(binary.BigEndian.Uint32(page[hdrOff+8 : hdrOff+12]))
		ptrBase := hdrOff + 12
		var rows [][]any
		for i := 0; i < cellCount; i++ {
			if ptrBase+2*i+2 > len(page) {
				break
			}
			cellOff := int(binary.BigEndian.Uint16(page[ptrBase+2*i : ptrBase+2*i+2]))
			if cellOff+4 > len(page) {
				continue
			}
			leftChild := int(binary.BigEndian.Uint32(page[cellOff : cellOff+4]))
			sub, err := db.readBTreeRowsVisited(leftChild, visited)
			if err != nil {
				return nil, err
			}
			rows = append(rows, sub...)
		}
		if rightChild > 0 {
			sub, err := db.readBTreeRowsVisited(rightChild, visited)
			if err != nil {
				return nil, err
			}
			rows = append(rows, sub...)
		}
		return rows, nil

	default:
		return nil, fmt.Errorf("sqlite: неподдерживаемый тип B-tree страницы 0x%02x", pageType)
	}
}

// readSQLiteVarint декодирует big-endian varint (до 9 байт) формата SQLite 3.
func readSQLiteVarint(buf []byte) (int64, int) {
	var v uint64
	for i := 0; i < 9 && i < len(buf); i++ {
		b := buf[i]
		if i == 8 {
			v = (v << 8) | uint64(b)
			return int64(v), 9
		}
		v = (v << 7) | uint64(b&0x7f)
		if b&0x80 == 0 {
			return int64(v), i + 1
		}
	}
	return int64(v), len(buf)
}

func decodeSQLiteRecord(payload []byte) ([]any, error) {
	if len(payload) == 0 {
		return nil, errors.New("sqlite: пустая запись")
	}
	hdrLen, n := readSQLiteVarint(payload)
	if hdrLen <= 0 || int(hdrLen) > len(payload) {
		return nil, errors.New("sqlite: некорректная длина заголовка записи")
	}
	var serialTypes []int64
	pos := n
	for pos < int(hdrLen) {
		st, k := readSQLiteVarint(payload[pos:hdrLen])
		if k == 0 {
			break
		}
		serialTypes = append(serialTypes, st)
		pos += k
	}

	valPos := int(hdrLen)
	vals := make([]any, 0, len(serialTypes))
	for _, st := range serialTypes {
		switch {
		case st == 0:
			vals = append(vals, nil)
		case st == 1:
			if valPos+1 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			vals = append(vals, int64(int8(payload[valPos])))
			valPos++
		case st == 2:
			if valPos+2 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			vals = append(vals, int64(int16(binary.BigEndian.Uint16(payload[valPos:valPos+2]))))
			valPos += 2
		case st == 3:
			if valPos+3 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			v := int32(payload[valPos])<<16 | int32(payload[valPos+1])<<8 | int32(payload[valPos+2])
			if v&0x800000 != 0 {
				v |= ^0xffffff
			}
			vals = append(vals, int64(v))
			valPos += 3
		case st == 4:
			if valPos+4 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			vals = append(vals, int64(int32(binary.BigEndian.Uint32(payload[valPos:valPos+4]))))
			valPos += 4
		case st == 5:
			if valPos+6 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			var u uint64
			for i := 0; i < 6; i++ {
				u = (u << 8) | uint64(payload[valPos+i])
			}
			if u&0x800000000000 != 0 {
				u |= 0xffff000000000000
			}
			vals = append(vals, int64(u))
			valPos += 6
		case st == 6:
			if valPos+8 > len(payload) {
				vals = append(vals, int64(0))
				continue
			}
			vals = append(vals, int64(binary.BigEndian.Uint64(payload[valPos:valPos+8])))
			valPos += 8
		case st == 7:
			if valPos+8 > len(payload) {
				vals = append(vals, float64(0))
				continue
			}
			bits := binary.BigEndian.Uint64(payload[valPos : valPos+8])
			vals = append(vals, math.Float64frombits(bits))
			valPos += 8
		case st == 8:
			vals = append(vals, int64(0))
		case st == 9:
			vals = append(vals, int64(1))
		case st >= 12 && st%2 == 0:
			size := int((st - 12) / 2)
			end := min(valPos+size, len(payload))
			cp := make([]byte, end-valPos)
			copy(cp, payload[valPos:end])
			vals = append(vals, cp)
			valPos = end
		case st >= 13 && st%2 == 1:
			size := int((st - 13) / 2)
			end := min(valPos+size, len(payload))
			vals = append(vals, string(payload[valPos:end]))
			valPos = end
		default:
			vals = append(vals, nil)
		}
	}
	return vals, nil
}

var reCreateTableBody = regexp.MustCompile(`(?is)\((.*)\)`)

func parseCreateTableColumns(sql string) []string {
	m := reCreateTableBody.FindStringSubmatch(sql)
	if len(m) < 2 {
		return nil
	}
	body := m[1]
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, body[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, body[start:])

	var cols []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		upper := strings.ToUpper(part)
		if strings.HasPrefix(upper, "PRIMARY ") ||
			strings.HasPrefix(upper, "UNIQUE ") ||
			strings.HasPrefix(upper, "CONSTRAINT ") ||
			strings.HasPrefix(upper, "FOREIGN ") ||
			strings.HasPrefix(upper, "CHECK ") {
			continue
		}
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		name := strings.Trim(fields[0], "`\"[]")
		cols = append(cols, strings.ToLower(name))
	}
	return cols
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	default:
		return 0
	}
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return ""
	}
}

func asBytes(v any) []byte {
	switch x := v.(type) {
	case []byte:
		return x
	case string:
		return []byte(x)
	default:
		return nil
	}
}
