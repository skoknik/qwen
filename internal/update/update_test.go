package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/godl/godl/internal/utils"
)

func TestCheckLatestAndVerifySHA256(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v9.9.9","name":"godl 9.9.9","html_url":"https://github.com/godl/godl/releases/tag/v9.9.9"}`))
	}))
	defer srv.Close()

	u := New(utils.NewClient())
	u.APIBase = srv.URL
	rel, hasUpdate, err := u.CheckLatest(context.Background())
	if err != nil {
		t.Fatalf("CheckLatest: %v", err)
	}
	if !hasUpdate || rel.TagName != "v9.9.9" {
		t.Fatalf("неожиданный результат: hasUpdate=%v rel=%+v", hasUpdate, rel)
	}

	payload := []byte("godl-binary-payload")
	sum := sha256.Sum256(payload)
	if err := VerifySHA256(payload, hex.EncodeToString(sum[:])); err != nil {
		t.Fatalf("VerifySHA256 valid: %v", err)
	}
	if err := VerifySHA256(payload, "0000"); err == nil {
		t.Fatal("ожидалась ошибка несовпадения SHA256")
	}
}
