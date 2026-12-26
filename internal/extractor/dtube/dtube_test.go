package dtube

import (
	"net/url"
	"testing"
)

func TestDTubeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://d.tube/#!/v/alice/qm12345abc")
	if !e.Accept(u) {
		t.Fatal("expected d.tube URL to be accepted")
	}
	raw := []byte(`{"author":"alice","link":"qm12345abc","json":{"title":"Decentralized Video","dur":320,"files":{"ipfs":{"gw":"https://ipfs.d.tube/ipfs","vid":{"src":"QmVideoHash123"},"img":{"360":"QmThumbHash"}}}}}`)
	info, err := ParseContentJSON(raw, "alice", "qm12345abc", u.String())
	if err != nil {
		t.Fatalf("ParseContentJSON error: %v", err)
	}
	if info.Title != "Decentralized Video" || len(info.Formats) != 1 || info.Formats[0].URL != "https://ipfs.d.tube/ipfs/QmVideoHash123" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
