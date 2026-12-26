package cli

import (
	"flag"
	"strings"
	"testing"

	"github.com/godl/godl/internal/utils"
)

func TestAllREADMEFlagsRegisterAndParse(t *testing.T) {
	if len(READMEFlags) < 360 {
		t.Fatalf("expected all 368 README.md flags, got %d", len(READMEFlags))
	}

	fs := flag.NewFlagSet("godl-test", flag.ContinueOnError)
	var o options
	RegisterAllREADMEFlags(fs, &o)

	args := []string{
		"--output", "%(title)s.%(ext)s",
		"--quiet",
		"--format", "bv+ba",
		"-R", "7",
		"--no-check-certificates",
		"--user-agent", "CustomAgent/1.0",
		"--referer", "https://example.com/",
		"--add-headers", "X-One: 1",
		"--add-headers", "X-Two: 2",
		"--extractor-args", "youtube:player_client=ios,web;jsc_trace=true",
		"--get-title",
		"--dateafter", "20240101",
	}
	if err := fs.Parse(args); err != nil {
		t.Fatalf("fs.Parse failed: %v", err)
	}
	if o.Output != "%(title)s.%(ext)s" || !o.Silent || o.Format != "bv+ba" || o.Retries != 7 {
		t.Fatalf("direct aliases did not bind properly: %+v", o)
	}
	if !o.Extra.Bool("no-check-certificates") || !o.Extra.Bool("get-title") {
		t.Fatalf("expected boolean README flags to be set")
	}
	if got := o.Extra.GetAll("add-headers"); len(got) != 2 {
		t.Fatalf("expected 2 --add-headers values, got %v", got)
	}
	ea := o.Extra.ParseExtractorArgs()
	if len(ea["youtube"]["player_client"]) != 2 || ea["youtube"]["jsc_trace"][0] != "true" {
		t.Fatalf("unexpected ParseExtractorArgs: %+v", ea)
	}

	client := utils.NewClient()
	if err := configureClientTLSAndHeaders(client, o.Extra); err != nil {
		t.Fatalf("configureClientTLSAndHeaders failed: %v", err)
	}
	if client.UA != "CustomAgent/1.0" || client.Headers["Referer"] != "https://example.com/" || client.Headers["X-One"] != "1" {
		t.Fatalf("headers not applied: UA=%q headers=%+v", client.UA, client.Headers)
	}

	// Verify completions cover deep README flags too
	bash, err := GenerateCompletion("bash")
	if err != nil {
		t.Fatal(err)
	}
	for _, must := range []string{"--no-check-certificates", "--client-certificate", "--extractor-args", "--dump-single-json", "--ffmpeg-location"} {
		if !strings.Contains(bash, must) {
			t.Errorf("bash completion missing %s", must)
		}
	}
}
