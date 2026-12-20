package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	data := []byte("zip bytes")
	p := base64.StdEncoding.EncodeToString(pub)
	s := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data))
	if err := verify(p, s, data); err != nil {
		t.Fatal(err)
	}
	if err := verify(p, s, []byte("other")); err == nil {
		t.Fatal("a tampered zip verified")
	}
	other, _, _ := ed25519.GenerateKey(nil)
	if err := verify(base64.StdEncoding.EncodeToString(other), s, data); err == nil {
		t.Fatal("another key verified")
	}
}

func TestAppcast(t *testing.T) {
	b, err := appcast("2.0.0", "https://github.com/liamhess/clipiary/releases/download/v2.0.0/Clipiary-2.0.0-macos-arm64.zip", "c2ln", 1234, "### Changed\n- Clipiary 2 & more <b>", time.Date(2026, 12, 20, 11, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		`<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">`,
		`<sparkle:version>2.0.0</sparkle:version>`,
		`<sparkle:minimumSystemVersion>14.0</sparkle:minimumSystemVersion>`,
		`<sparkle:hardwareRequirements>arm64</sparkle:hardwareRequirements>`,
		`<description sparkle:format="markdown">### Changed&#xA;- Clipiary 2 &amp; more &lt;b&gt;`,
		`url="https://github.com/liamhess/clipiary/releases/download/v2.0.0/Clipiary-2.0.0-macos-arm64.zip"`,
		`sparkle:edSignature="c2ln"`, `length="1234"`, `Sun, 20 Dec 2026 11:00:00 +0000`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in\n%s", want, s)
		}
	}
}
