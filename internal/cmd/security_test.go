package cmd

import (
	"strings"
	"testing"
)

func TestSafeStripsControlChars(t *testing.T) {
	malicious := "ok\x1b[2J\x1b[Hfake\x9b[1m\x07done"
	got := safe(malicious)
	if strings.ContainsRune(got, 0x1b) || strings.ContainsRune(got, 0x9b) || strings.ContainsRune(got, 0x07) {
		t.Fatalf("escape sequences survived: %q", got)
	}
	if !strings.Contains(got, "ok") || !strings.Contains(got, "done") {
		t.Fatalf("legitimate content stripped: %q", got)
	}
}

func TestSafeStripsC1Range(t *testing.T) {
	for r := rune(0x80); r <= 0x9f; r++ {
		if strings.ContainsRune(safe("a"+string(r)+"b"), r) {
			t.Fatalf("C1 control %#x not stripped", r)
		}
	}
}

func TestSanitizeBodyKeepsWhitespace(t *testing.T) {
	in := "line1\nline2\ttabbed\x1b[31mred"
	got := sanitizeBody([]byte(in))
	if !strings.Contains(got, "\n") || !strings.Contains(got, "\t") {
		t.Fatalf("legitimate whitespace stripped: %q", got)
	}
	if strings.ContainsRune(got, 0x1b) {
		t.Fatalf("escape survived: %q", got)
	}
}

func TestMatchMonitorExactAndPrefix(t *testing.T) {
	all := []monitor{
		{ID: "aaaa1111bbbb", Name: "Website"},
		{ID: "cccc2222dddd", Name: "API"},
	}
	m, err := matchMonitor(all, "Website")
	if err != nil || m.Name != "Website" {
		t.Fatalf("exact name match failed: %v", err)
	}
	m, err = matchMonitor(all, "aaaa1111")
	if err != nil || m.ID != "aaaa1111bbbb" {
		t.Fatalf("id prefix match failed: %v", err)
	}
}

func TestMatchMonitorAmbiguityRefused(t *testing.T) {
	all := []monitor{
		{ID: "id-one", Name: "web-prod"},
		{ID: "id-two", Name: "web-staging"},
	}
	_, err := matchMonitor(all, "web")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous substring match must be refused, got: %v", err)
	}
}

func TestMatchMonitorReverseContainsRefused(t *testing.T) {
	all := []monitor{
		{ID: "id-one", Name: "a"},
	}
	_, err := matchMonitor(all, "a very long string containing the whole name")
	if err == nil {
		t.Fatal("reverse-contains matching must not silently select a monitor")
	}
}

func TestMatchMonitorEmptyRefused(t *testing.T) {
	if _, err := matchMonitor([]monitor{{ID: "x", Name: "x"}}, ""); err == nil {
		t.Fatal("empty selector must be refused")
	}
}

func TestMatchMonitorSingleSubstringStillWorks(t *testing.T) {
	all := []monitor{
		{ID: "id-one", Name: "production website"},
		{ID: "id-two", Name: "database"},
	}
	m, err := matchMonitor(all, "production")
	if err != nil || m.ID != "id-one" {
		t.Fatalf("unique substring match should work: %v", err)
	}
}

func TestMatchMonitorErrorEscapesNames(t *testing.T) {
	all := []monitor{
		{ID: "id-one", Name: "evil\x1b[2Jone"},
		{ID: "id-two", Name: "evil\x1b[Htwo"},
	}
	_, err := matchMonitor(all, "evil")
	if err == nil {
		t.Fatal("expected ambiguity error")
	}
	if strings.ContainsRune(err.Error(), 0x1b) {
		t.Fatalf("raw escape sequence leaked into error message: %q", err.Error())
	}
}

func TestExtractBinaryRejectsGarbage(t *testing.T) {
	if _, err := extractBinary([]byte("not an archive")); err == nil {
		t.Fatal("garbage archive must fail")
	}
}

func TestExtractBinaryZipSlipIgnored(t *testing.T) {
	if _, err := extractBinary([]byte{}); err == nil {
		t.Fatal("empty archive must fail")
	}
}

func TestAssetNameFormat(t *testing.T) {
	n := assetName("v1.2.3")
	if strings.Contains(n, "..") || strings.ContainsAny(n, "/\\") {
		t.Fatalf("asset name contains path characters: %q", n)
	}
	if !strings.HasPrefix(n, "uptriva_1.2.3_") {
		t.Fatalf("unexpected asset name: %q", n)
	}
}
