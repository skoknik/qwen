package cookies

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// BrowserSpec описывает разобранную спецификацию --cookies-from-browser:
// BROWSER[+KEYRING][:PROFILE][::CONTAINER] (1-to-1 с yt-dlp).
type BrowserSpec struct {
	Browser   string
	Keyring   string
	Profile   string
	Container string
}

// ParseBrowserSpec разбирает строку вида "chrome+gnomekeyring:Default" или "firefox:default-release::Personal".
func ParseBrowserSpec(spec string) (BrowserSpec, error) {
	s := strings.TrimSpace(spec)
	if s == "" {
		return BrowserSpec{}, errors.New("cookies: пустая спецификация браузера")
	}
	var out BrowserSpec
	if idx := strings.Index(s, "::"); idx >= 0 {
		out.Container = strings.TrimSpace(s[idx+2:])
		s = s[:idx]
	}
	if idx := strings.Index(s, ":"); idx >= 0 {
		out.Profile = strings.TrimSpace(s[idx+1:])
		s = s[:idx]
	}
	if idx := strings.Index(s, "+"); idx >= 0 {
		out.Keyring = strings.ToLower(strings.TrimSpace(s[idx+1:]))
		s = s[:idx]
	}
	out.Browser = strings.ToLower(strings.TrimSpace(s))
	if out.Browser == "" {
		return BrowserSpec{}, errors.New("cookies: не указано имя браузера")
	}
	return out, nil
}

// PBKDF2SHA1 — чистая реализация PBKDF2-HMAC-SHA1 (RFC 2898) на стандартной библиотеке Go,
// используемая Chromium для генерации ключа AES-128-CBC (salt="saltysalt", Linux=1 итер., macOS=1003 итер.).
func PBKDF2SHA1(password, salt []byte, iter, keyLen int) []byte {
	const hashLen = sha1.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockIdx [4]byte

	for block := 1; block <= numBlocks; block++ {
		binary.BigEndian.PutUint32(blockIdx[:], uint32(block))
		mac := hmac.New(sha1.New, password)
		mac.Write(salt)
		mac.Write(blockIdx[:])
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)

		for i := 1; i < iter; i++ {
			mac = hmac.New(sha1.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// DecryptChromiumV10CBC расшифровывает куки Chromium формата v10/v11 (Linux SecretService / macOS Keychain):
// AES-128-CBC с ключом PBKDF2-HMAC-SHA1(password, "saltysalt", iterations, 16) и IV из 16 пробелов.
func DecryptChromiumV10CBC(ciphertext, password []byte, iterations int) ([]byte, error) {
	if len(ciphertext) < 3+aes.BlockSize {
		return nil, errors.New("cookies: зашифрованное значение слишком короткое")
	}
	prefix := string(ciphertext[:3])
	if prefix != "v10" && prefix != "v11" {
		return nil, fmt.Errorf("cookies: неподдерживаемый префикс %q", prefix)
	}
	body := ciphertext[3:]
	if len(body)%aes.BlockSize != 0 {
		return nil, errors.New("cookies: длина шифротекста не кратна блоку AES")
	}
	if iterations <= 0 {
		iterations = 1
	}
	key := PBKDF2SHA1(password, []byte("saltysalt"), iterations, 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv := []byte("                ") // 16 пробелов (0x20)
	plain := make([]byte, len(body))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, body)
	return pkcs7Unpad(plain, aes.BlockSize)
}

// DecryptChromiumGCM расшифровывает куки Windows Chrome/Edge/Brave формата v10/v11:
// 3-байтный префикс + 12-байтный nonce + AES-256-GCM ciphertext+tag (ключ 32 байта после DPAPI).
func DecryptChromiumGCM(ciphertext, key []byte) ([]byte, error) {
	if len(ciphertext) < 3+12+16 {
		return nil, errors.New("cookies: шифротекст AES-GCM слишком короткий")
	}
	prefix := string(ciphertext[:3])
	if prefix != "v10" && prefix != "v11" {
		return nil, fmt.Errorf("cookies: неподдерживаемый GCM-префикс %q", prefix)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := ciphertext[3:15]
	enc := ciphertext[15:]
	return gcm.Open(nil, nonce, enc, nil)
}

// StripChromiumHostDigest удаляет 32-байтный SHA-256 префикс домена, который Chromium 130+ (DB v24+)
// добавляет перед расшифрованным значением куки.
func StripChromiumHostDigest(plain []byte, hostKey string) []byte {
	if len(plain) >= sha256.Size && hostKey != "" {
		sum := sha256.Sum256([]byte(hostKey))
		match := true
		for i := 0; i < sha256.Size; i++ {
			if plain[i] != sum[i] {
				match = false
				break
			}
		}
		if match {
			return plain[sha256.Size:]
		}
	}
	return plain
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("cookies: некорректная длина PKCS#7")
	}
	padLen := int(data[len(data)-1])
	if padLen == 0 || padLen > blockSize || padLen > len(data) {
		return nil, errors.New("cookies: некорректный PKCS#7 padding")
	}
	for _, b := range data[len(data)-padLen:] {
		if int(b) != padLen {
			return nil, errors.New("cookies: повреждённый PKCS#7 padding")
		}
	}
	return data[:len(data)-padLen], nil
}

// LoadFirefoxSQLite читает таблицу moz_cookies из файла Firefox cookies.sqlite.
func LoadFirefoxSQLite(path string) (*Jar, error) {
	db, err := OpenSQLiteFile(path)
	if err != nil {
		return nil, err
	}
	return parseFirefoxDB(db)
}

func parseFirefoxDB(db *SQLiteDB) (*Jar, error) {
	rows, err := db.ReadTable("moz_cookies")
	if err != nil {
		return nil, err
	}
	jar := &Jar{}
	for _, r := range rows {
		name := asString(r["name"])
		if name == "" {
			continue
		}
		ck := &http.Cookie{
			Name:     name,
			Value:    asString(r["value"]),
			Domain:   asString(r["host"]),
			Path:     asString(r["path"]),
			Secure:   asInt64(r["issecure"]) != 0,
			HttpOnly: asInt64(r["ishttponly"]) != 0,
		}
		if exp := asInt64(r["expiry"]); exp > 0 {
			ck.Expires = time.Unix(exp, 0).UTC()
		}
		jar.Items = append(jar.Items, ck)
	}
	return jar, nil
}

// LoadChromiumSQLite читает таблицу cookies из Chromium SQLite-базы и при наличии key
// расшифровывает encrypted_value через AES-256-GCM (isGCM=true) или AES-128-CBC (isGCM=false).
func LoadChromiumSQLite(path string, key []byte, isGCM bool, iterations int) (*Jar, error) {
	db, err := OpenSQLiteFile(path)
	if err != nil {
		return nil, err
	}
	return parseChromiumDB(db, key, isGCM, iterations)
}

// chromeEpochOffsetSec — разница в секундах между 1601-01-01 и 1970-01-01.
const chromeEpochOffsetSec = 11644473600

func parseChromiumDB(db *SQLiteDB, key []byte, isGCM bool, iterations int) (*Jar, error) {
	rows, err := db.ReadTable("cookies")
	if err != nil {
		return nil, err
	}
	jar := &Jar{}
	for _, r := range rows {
		name := asString(r["name"])
		if name == "" {
			continue
		}
		hostKey := asString(r["host_key"])
		val := asString(r["value"])
		if val == "" {
			if enc := asBytes(r["encrypted_value"]); len(enc) > 0 && len(key) > 0 {
				var dec []byte
				var derr error
				if isGCM {
					dec, derr = DecryptChromiumGCM(enc, key)
				} else {
					dec, derr = DecryptChromiumV10CBC(enc, key, iterations)
				}
				if derr == nil {
					dec = StripChromiumHostDigest(dec, hostKey)
					val = string(dec)
				}
			}
		}
		ck := &http.Cookie{
			Name:     name,
			Value:    val,
			Domain:   hostKey,
			Path:     asString(r["path"]),
			Secure:   asInt64(r["is_secure"]) != 0,
			HttpOnly: asInt64(r["is_httponly"]) != 0,
		}
		if expUTC := asInt64(r["expires_utc"]); expUTC > 0 {
			unixSec := expUTC/1_000_000 - chromeEpochOffsetSec
			if unixSec > 0 {
				ck.Expires = time.Unix(unixSec, 0).UTC()
			}
		}
		jar.Items = append(jar.Items, ck)
	}
	return jar, nil
}

// LoadFromBrowser загружает куки из локального профиля браузера по спецификации
// BROWSER[+KEYRING][:PROFILE][::CONTAINER] (--cookies-from-browser).
func LoadFromBrowser(spec string) (*Jar, error) {
	bs, err := ParseBrowserSpec(spec)
	if err != nil {
		return nil, err
	}

	// Если передан прямой путь к профилю/файлу в Profile, пробуем его первым.
	var bases []string
	if bs.Profile != "" && (filepath.IsAbs(bs.Profile) || strings.Contains(bs.Profile, string(os.PathSeparator))) {
		bases = append(bases, bs.Profile)
	}
	bases = append(bases, BrowserProfilePaths(bs.Browser)...)

	if bs.Browser == "firefox" || bs.Browser == "librewolf" {
		for _, base := range bases {
			candidates := findFirefoxCookieFiles(base, bs.Profile)
			for _, p := range candidates {
				if jar, err := LoadFirefoxSQLite(p); err == nil {
					return jar, nil
				}
			}
		}
		return nil, fmt.Errorf("cookies: файл Firefox cookies.sqlite не найден для %q", spec)
	}

	// Chromium-семейство (chrome, chromium, brave, edge, vivaldi, opera).
	profileDir := bs.Profile
	if profileDir == "" {
		profileDir = "Default"
	}
	password := []byte("peanuts") // Linux v10 default fallback secret
	iters := 1
	if runtime.GOOS == "darwin" {
		iters = 1003
	}
	for _, base := range bases {
		candidates := []string{
			filepath.Join(base, profileDir, "Network", "Cookies"),
			filepath.Join(base, profileDir, "Cookies"),
			filepath.Join(base, "Network", "Cookies"),
			filepath.Join(base, "Cookies"),
		}
		for _, p := range candidates {
			if _, statErr := os.Stat(p); statErr == nil {
				return LoadChromiumSQLite(p, password, false, iters)
			}
		}
	}
	return nil, fmt.Errorf("cookies: файл Chromium Cookies не найден для %q", spec)
}

func findFirefoxCookieFiles(base, profile string) []string {
	var out []string
	direct := filepath.Join(base, "cookies.sqlite")
	if _, err := os.Stat(direct); err == nil {
		out = append(out, direct)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if profile != "" && !strings.Contains(strings.ToLower(e.Name()), strings.ToLower(profile)) {
			continue
		}
		p := filepath.Join(base, e.Name(), "cookies.sqlite")
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}
