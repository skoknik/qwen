package cookies

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestParseBrowserSpec(t *testing.T) {
	bs, err := ParseBrowserSpec("firefox+kwallet:default-release::Personal")
	if err != nil {
		t.Fatalf("ParseBrowserSpec failed: %v", err)
	}
	if bs.Browser != "firefox" || bs.Keyring != "kwallet" || bs.Profile != "default-release" || bs.Container != "Personal" {
		t.Fatalf("unexpected spec: %+v", bs)
	}
}

func TestPBKDF2SHA1RFC6070Vector(t *testing.T) {
	// RFC 6070: P="password", S="salt", c=2, dkLen=20 -> ea6c014dc72d6f8ccd1ed92ace1d41f0d8de8957
	got := PBKDF2SHA1([]byte("password"), []byte("salt"), 2, 20)
	want := "ea6c014dc72d6f8ccd1ed92ace1d41f0d8de8957"
	if hex.EncodeToString(got) != want {
		t.Fatalf("PBKDF2SHA1 mismatch: got %x, want %s", got, want)
	}
}

func TestDecryptChromiumV10CBCAndHostDigest(t *testing.T) {
	password := []byte("peanuts")
	key := PBKDF2SHA1(password, []byte("saltysalt"), 1, 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}

	host := ".youtube.com"
	digest := sha256.Sum256([]byte(host))
	secret := append(digest[:], []byte("SID=abc123")...)
	padLen := aes.BlockSize - (len(secret) % aes.BlockSize)
	padded := append(secret, make([]byte, padLen)...)
	for i := len(secret); i < len(padded); i++ {
		padded[i] = byte(padLen)
	}

	iv := []byte("                ")
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	wire := append([]byte("v10"), ct...)

	plain, err := DecryptChromiumV10CBC(wire, password, 1)
	if err != nil {
		t.Fatalf("DecryptChromiumV10CBC failed: %v", err)
	}
	cleaned := StripChromiumHostDigest(plain, host)
	if string(cleaned) != "SID=abc123" {
		t.Fatalf("unexpected decrypted cookie: %q", string(cleaned))
	}
}

func TestDecryptChromiumGCM(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := []byte("0123456789ab")
	sealed := gcm.Seal(nil, nonce, []byte("SAPISID=xyz987"), nil)
	wire := append(append([]byte("v10"), nonce...), sealed...)

	plain, err := DecryptChromiumGCM(wire, key)
	if err != nil {
		t.Fatalf("DecryptChromiumGCM failed: %v", err)
	}
	if string(plain) != "SAPISID=xyz987" {
		t.Fatalf("unexpected GCM plaintext: %q", string(plain))
	}
}

// buildSyntheticSQLite создаёт валидный 2-страничный SQLite 3 файл (pageSize=4096):
// страница 1 — sqlite_master с 1 таблицей; страница 2 — leaf-страница данных таблицы.
func buildSyntheticSQLite(tableName, createSQL string, rows [][]any) []byte {
	const pageSize = 4096
	buf := make([]byte, pageSize*2)
	copy(buf[:16], []byte(sqliteHeaderMagic))
	binary.BigEndian.PutUint16(buf[16:18], pageSize)

	writeLeafPage(buf[0:pageSize], 100, [][]any{
		{"table", tableName, tableName, int64(2), createSQL},
	})
	writeLeafPage(buf[pageSize:pageSize*2], 0, rows)
	return buf
}

func writeLeafPage(page []byte, hdrOff int, rows [][]any) {
	page[hdrOff] = 0x0d
	binary.BigEndian.PutUint16(page[hdrOff+3:hdrOff+5], uint16(len(rows)))
	cursor := len(page)
	ptrBase := hdrOff + 8

	for i, row := range rows {
		rec := encodeTestRecord(row)
		cell := append(encodeTestVarint(int64(len(rec))), encodeTestVarint(int64(i+1))...)
		cell = append(cell, rec...)
		cursor -= len(cell)
		copy(page[cursor:], cell)
		binary.BigEndian.PutUint16(page[ptrBase+2*i:ptrBase+2*i+2], uint16(cursor))
	}
	binary.BigEndian.PutUint16(page[hdrOff+5:hdrOff+7], uint16(cursor))
}

func encodeTestRecord(vals []any) []byte {
	var stBytes []byte
	var body []byte
	for _, v := range vals {
		switch x := v.(type) {
		case string:
			st := int64(len(x)*2 + 13)
			stBytes = append(stBytes, encodeTestVarint(st)...)
			body = append(body, []byte(x)...)
		case []byte:
			st := int64(len(x)*2 + 12)
			stBytes = append(stBytes, encodeTestVarint(st)...)
			body = append(body, x...)
		case int64:
			stBytes = append(stBytes, encodeTestVarint(6)...)
			var b [8]byte
			binary.BigEndian.PutUint64(b[:], uint64(x))
			body = append(body, b[:]...)
		default:
			stBytes = append(stBytes, encodeTestVarint(0)...)
		}
	}
	hdrLen := len(stBytes) + 1
	hdr := append(encodeTestVarint(int64(hdrLen)), stBytes...)
	return append(hdr, body...)
}

func encodeTestVarint(v int64) []byte {
	u := uint64(v)
	if u < 0x80 {
		return []byte{byte(u)}
	}
	var rev []byte
	rev = append(rev, byte(u&0x7f))
	u >>= 7
	for u > 0 {
		rev = append(rev, byte((u&0x7f)|0x80))
		u >>= 7
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

func TestPureGoSQLiteReadsFirefoxAndChromiumCookies(t *testing.T) {
	ffSQL := "CREATE TABLE moz_cookies (name TEXT, value TEXT, host TEXT, path TEXT, expiry INTEGER, isSecure INTEGER, isHttpOnly INTEGER)"
	ffBytes := buildSyntheticSQLite("moz_cookies", ffSQL, [][]any{
		{"PREF", "f6=400", ".youtube.com", "/", int64(1893456000), int64(1), int64(1)},
	})

	dir := t.TempDir()
	ffPath := filepath.Join(dir, "cookies.sqlite")
	if err := os.WriteFile(ffPath, ffBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	jar, err := LoadFirefoxSQLite(ffPath)
	if err != nil {
		t.Fatalf("LoadFirefoxSQLite failed: %v", err)
	}
	if len(jar.Items) != 1 || jar.Items[0].Name != "PREF" || jar.Items[0].Value != "f6=400" || !jar.Items[0].Secure {
		t.Fatalf("unexpected Firefox cookies: %+v", jar.Items)
	}

	// Chromium encrypted_value с AES-256-GCM
	key := make([]byte, 32)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := []byte("abcdefghijkl")
	encVal := append(append([]byte("v10"), nonce...), gcm.Seal(nil, nonce, []byte("secret_token"), nil)...)

	crSQL := "CREATE TABLE cookies (host_key TEXT, name TEXT, value TEXT, path TEXT, expires_utc INTEGER, is_secure INTEGER, is_httponly INTEGER, encrypted_value BLOB)"
	crBytes := buildSyntheticSQLite("cookies", crSQL, [][]any{
		{".vimeo.com", "vuid", "", "/", int64((1893456000 + chromeEpochOffsetSec) * 1_000_000), int64(1), int64(0), encVal},
	})
	crPath := filepath.Join(dir, "Cookies")
	if err := os.WriteFile(crPath, crBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	cJar, err := LoadChromiumSQLite(crPath, key, true, 0)
	if err != nil {
		t.Fatalf("LoadChromiumSQLite failed: %v", err)
	}
	if len(cJar.Items) != 1 || cJar.Items[0].Name != "vuid" || cJar.Items[0].Value != "secret_token" {
		t.Fatalf("unexpected Chromium cookies: %+v", cJar.Items)
	}
}
