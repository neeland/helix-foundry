package sample

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCurated(t *testing.T, name, body string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(SamplesDirEnv, dir)
	if err := os.WriteFile(filepath.Join(dir, name+".json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCuratedSampleIsDescribedAndDrafted(t *testing.T) {
	writeCurated(t, "rules", `{"title":"Rules","tables":["instruments","provisions"],
		"definition":{"format":"agent_bundle","status":"done","mappings_toml":"source = \"{{table:instruments}}\" other = \"{{table:provisions}}\""}}`)

	info, err := Describe("rules")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Rules" || len(info.Tables) != 2 || info.Documents {
		t.Fatalf("Describe = %+v, want the file's title and tables, and no documents", info)
	}
	def, err := Draft("rules", map[string]string{"instruments": "src_a", "provisions": "src_b"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := string(def); !strings.Contains(got, "src_a") || !strings.Contains(got, "src_b") || strings.Contains(got, "{{") {
		t.Fatalf("Draft left placeholders or missed a source id: %s", got)
	}
	if _, err := Draft("rules", map[string]string{"instruments": "src_a"}, ""); err == nil {
		t.Fatal("Draft filled a sample whose table is missing")
	}
}

func TestCuratedSampleWithDocumentsNeedsTheirSet(t *testing.T) {
	writeCurated(t, "docs", `{"tables":["t"],"definition":{"mappings_toml":"{{table:t}} {{set}}"}}`)
	info, err := Describe("docs")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Documents || info.Title != "docs" {
		t.Fatalf("Describe = %+v, want documents and the name as the title", info)
	}
	if _, err := Draft("docs", map[string]string{"t": "src_t"}, ""); err == nil {
		t.Fatal("Draft filled {{set}} with no set")
	}
}

func TestUnknownOrUnsafeSampleNamesAreRefused(t *testing.T) {
	writeCurated(t, "rules", `{"tables":["t"],"definition":{}}`)
	for _, name := range []string{"missing", "../rules", "Rules", ""} {
		if _, err := Describe(name); err == nil {
			t.Errorf("Describe(%q) found a sample", name)
		}
	}
	if info, err := Describe(Acme); err != nil || !info.Documents || len(info.Tables) != len(Tables) {
		t.Fatalf("Describe(acme) = %+v, %v", info, err)
	}
}
