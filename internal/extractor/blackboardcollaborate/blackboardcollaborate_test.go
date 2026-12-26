package blackboardcollaborate

import (
	"net/url"
	"testing"
)

func TestBlackboardCollaborateAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://us.bbcollab.com/recording/9f8e7d6c5b4a3210")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Blackboard Collaborate")
	}
	payload := []byte(`{"uid":"9f8e7d6c5b4a3210","name":"Algorithms Lecture 4","duration":3600000,"streams":{"WEB":"https://cdn.bbcollab.com/lecture4.mp4"}}`)
	info, err := ParseRecordingJSON(payload, "9f8e7d6c5b4a3210", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Algorithms Lecture 4" || info.Duration != 3600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
