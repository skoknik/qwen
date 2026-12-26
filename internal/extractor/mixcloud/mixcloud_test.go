package mixcloud

import (
	"encoding/base64"
	"net/url"
	"testing"
)

func TestMixcloudDecryptAndParse(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.mixcloud.com/dj/deep-house-set/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL mixcloud")
	}
	plain := "https://stream1.mixcloud.com/c/m4a/64/set.m4a"
	enc := make([]byte, len(plain))
	for i := range plain {
		enc[i] = plain[i] ^ decryptKey[i%len(decryptKey)]
	}
	b64 := base64.StdEncoding.EncodeToString(enc)
	got, err := DecryptURL(b64)
	if err != nil || got != plain {
		t.Fatalf("DecryptURL = %q, err=%v", got, err)
	}

	raw := []byte(`{"data":{"cloudcastLookup":{"id":"mc1","name":"Deep House Set","audioLength":3600,"owner":{"displayName":"DJ"},"streamInfo":{"url":"` + b64 + `"}}}}`)
	info, err := ParseGraphQL(raw, "deep-house-set", u.String())
	if err != nil {
		t.Fatalf("ParseGraphQL: %v", err)
	}
	if info.Formats[0].URL != plain {
		t.Fatalf("неожиданный URL: %s", info.Formats[0].URL)
	}
}
