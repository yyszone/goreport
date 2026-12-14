package reportengine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateCopiesAndEmbedsAttachments(t *testing.T) {
	root := t.TempDir()
	results := filepath.Join(root, "results")
	report := filepath.Join(root, "report")
	if err := os.MkdirAll(results, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(results, "layout.html"), []byte("<html><body>layout-debug</body></html>"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(results, "console.txt"), []byte("console-line-1\nconsole-line-2"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(results, "screen.png"), []byte("fake-png-for-copy-test"), 0644); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{
		"uuid": "case-1", "name": "attachment test", "fullName": "suite.attachment test", "status": "passed", "start": 1000, "stop": 1800,
		"attachments": []any{
			map[string]string{"name": "SaveXML Layout", "source": "layout.html", "type": "text/html"},
			map[string]string{"name": "Console Log", "source": "console.txt", "type": "text/plain"},
			map[string]string{"name": "Screenshot", "source": "screen.png", "type": "image/png"},
		},
		"steps": []any{map[string]any{"name": "step with log", "status": "passed", "attachments": []any{map[string]string{"name": "step console", "source": "console.txt", "type": "text/plain"}}}},
	}
	b, _ := json.Marshal(payload)
	if err := os.WriteFile(filepath.Join(results, "case-1-result.json"), b, 0644); err != nil {
		t.Fatal(err)
	}
	if err := Generate(results, report); err != nil {
		t.Fatal(err)
	}
	var got Report
	data, err := os.ReadFile(filepath.Join(report, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 || len(got.Cases[0].Attachments) != 3 {
		t.Fatalf("unexpected attachments: %#v", got.Cases)
	}
	if !strings.Contains(got.Cases[0].Attachments[0].Content, "layout-debug") {
		t.Fatal("HTML content was not embedded")
	}
	if !strings.Contains(got.Cases[0].Attachments[1].Content, "console-line-1") {
		t.Fatal("console content was not embedded")
	}
	if _, err := os.Stat(filepath.Join(report, got.Cases[0].Attachments[2].Source)); err != nil {
		t.Fatalf("image attachment not copied: %v", err)
	}
	if !strings.Contains(string(mustRead(t, filepath.Join(report, "index.html"))), "build-version") {
		t.Fatal("version footer missing")
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
