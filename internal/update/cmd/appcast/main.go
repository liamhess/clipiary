// Command appcast writes the one Sparkle appcast entry that brings v1 users
// to v2 (docs/v2/Plan.md, "v1 → v2 handoff"): v1 (Sparkle 2.9) reads
// appcast.xml on main; v2 updates itself from releases.json after that.
//
//	appcast -zip Clipiary-2.0.0-macos-arm64.zip -version 2.0.0 -signature <sparkle:edSignature> \
//	        -public-key "$CLIPIARY_SPARKLE_PUBLIC_KEY" -notes notes.md -out appcast.xml
//
// The signature comes from Sparkle's sign_update (the SPARKLE_PRIVATE_KEY
// secret); it's checked against the public key v1 has built in, so a wrong
// key fails here, not on users' machines. The entry is for Apple silicon only
// (sparkle:hardwareRequirements arm64, Sparkle 2.9.0+): Intel Macs stay on 1.x.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Repo hosts the releases.
const Repo = "liamhess/clipiary"

func main() {
	zip := flag.String("zip", "", "the release zip")
	version := flag.String("version", "", "its version (2.0.0)")
	sig := flag.String("signature", "", "the zip's Sparkle EdDSA signature (base64, from sign_update)")
	pub := flag.String("public-key", "", "v1's SUPublicEDKey (base64)")
	notes := flag.String("notes", "", "release notes (Markdown file)")
	out := flag.String("out", "appcast.xml", "where to write the appcast")
	url := flag.String("url", "", "the zip's download URL (default: the GitHub release's; a local server for scripts/handoff-test.sh)")
	flag.Parse()
	log.SetFlags(0)
	data, err := os.ReadFile(*zip)
	if err != nil {
		log.Fatal(err)
	}
	if err := verify(*pub, *sig, data); err != nil {
		log.Fatal(err)
	}
	var md []byte
	if *notes != "" {
		if md, err = os.ReadFile(*notes); err != nil {
			log.Fatal(err)
		}
	}
	u := *url
	if u == "" {
		u = "https://github.com/" + Repo + "/releases/download/v" + *version + "/" + filepath.Base(*zip)
	}
	b, err := appcast(*version, u, *sig, int64(len(data)), string(md), time.Now())
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %s for %s\n", *out, *version)
}

// verify checks a Sparkle EdDSA signature (ed25519 over the file's bytes).
func verify(pub, sig string, data []byte) error {
	k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pub))
	if err != nil || len(k) != ed25519.PublicKeySize {
		return errors.New("the Sparkle public key isn't a base64 ed25519 key")
	}
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sig))
	if err != nil || len(s) != ed25519.SignatureSize {
		return errors.New("the Sparkle signature is malformed")
	}
	if !ed25519.Verify(k, data, s) {
		return errors.New("the zip's Sparkle signature doesn't match v1's public key: v1 wouldn't install it")
	}
	return nil
}

type rss struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Sparkle string   `xml:"xmlns:sparkle,attr"`
	Channel channel  `xml:"channel"`
}

type channel struct {
	Title string `xml:"title"`
	Item  item   `xml:"item"`
}

type item struct {
	Title                string      `xml:"title"`
	Version              string      `xml:"sparkle:version"`
	ShortVersion         string      `xml:"sparkle:shortVersionString"`
	MinimumSystemVersion string      `xml:"sparkle:minimumSystemVersion"`
	HardwareRequirements string      `xml:"sparkle:hardwareRequirements"`
	Description          description `xml:"description"`
	PubDate              string      `xml:"pubDate"`
	Enclosure            enclosure   `xml:"enclosure"`
}

type description struct {
	Format string `xml:"sparkle:format,attr"`
	Text   string `xml:",chardata"`
}

type enclosure struct {
	URL         string `xml:"url,attr"`
	EdSignature string `xml:"sparkle:edSignature,attr"`
	Length      int64  `xml:"length,attr"`
	Type        string `xml:"type,attr"`
}

func appcast(version, url, sig string, length int64, notes string, now time.Time) ([]byte, error) {
	if version == "" || url == "" {
		return nil, errors.New("-version and -zip are required")
	}
	doc := rss{Version: "2.0", Sparkle: "http://www.andymatuschak.org/xml-namespaces/sparkle", Channel: channel{
		Title: "Clipiary",
		Item: item{
			Title:   "Version " + version,
			Version: version, ShortVersion: version,
			MinimumSystemVersion: "14.0",
			HardwareRequirements: "arm64",
			Description:          description{Format: "markdown", Text: strings.TrimSpace(notes) + "\n"},
			PubDate:              now.UTC().Format(time.RFC1123Z),
			Enclosure: enclosure{
				URL:         url,
				EdSignature: strings.TrimSpace(sig), Length: length, Type: "application/octet-stream",
			},
		},
	}}
	b, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(b, '\n')...), nil
}
