package socks

import "testing"

func TestParseProxyURLAndConnectPacket(t *testing.T) {
	d, err := ParseProxyURL("socks5h://alice:secret@127.0.0.1:1080")
	if err != nil {
		t.Fatalf("ParseProxyURL: %v", err)
	}
	if d.Version != SOCKS5 || d.Username != "alice" || d.Password != "secret" {
		t.Fatalf("неожиданный dialer: %+v", d)
	}

	pkt := BuildSOCKS5Connect("example.com", 443)
	if pkt[0] != 0x05 || pkt[1] != 0x01 || pkt[3] != 0x03 || pkt[4] != byte(len("example.com")) {
		t.Fatalf("некорректный заголовок SOCKS5 CONNECT: %x", pkt)
	}
	if pkt[len(pkt)-2] != 0x01 || pkt[len(pkt)-1] != 0xbb {
		t.Fatalf("некорректный порт 443 в пакете: %x", pkt[len(pkt)-2:])
	}
}
