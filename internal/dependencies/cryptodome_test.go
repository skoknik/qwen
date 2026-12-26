package dependencies

import "testing"

func TestCryptodomeAESCBCRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	iv := []byte("fedcba9876543210")

	c, err := AES.New(key, ModeCBC, iv)
	if err != nil {
		t.Fatalf("AES.New failed: %v", err)
	}
	enc, err := c.Encrypt([]byte("godl-secret-payload"))
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}
	dec, err := c.Decrypt(enc)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if string(dec) != "godl-secret-payload" {
		t.Fatalf("unexpected round-trip payload: %q", string(dec))
	}
}
