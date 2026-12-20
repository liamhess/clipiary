package macos

import "testing"

func TestRTFRuns(t *testing.T) {
	rtf := `{\rtf1\ansi{\fonttbl{\f0 Helvetica;}{\f1 Courier;}}\f0\fs48 Title\par\fs24 plain {\b bold} {\i it} {\f1 mono}}`
	runs := RTFRuns([]byte(rtf))
	if len(runs) < 4 {
		t.Fatalf("%+v", runs)
	}
	var bold, italic, mono, big bool
	for _, r := range runs {
		bold = bold || (r.Bold && r.Text == "bold")
		italic = italic || (r.Italic && r.Text == "it")
		mono = mono || (r.Mono && r.Text == "mono")
		big = big || r.Size == 24
	}
	if !bold || !italic || !mono || !big {
		t.Fatalf("%+v", runs)
	}
	if RTFRuns([]byte("not rtf")) != nil && len(RTFRuns([]byte("not rtf"))) > 1 {
		t.Fatal("not RTF")
	}
}
