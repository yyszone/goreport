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
	html := string(mustRead(t, filepath.Join(report, "index.html")))
	const marker = "window.REPORT_DATA="
	start := strings.Index(html, marker)
	if start < 0 {
		t.Fatal("embedded report data missing")
	}
	start += len(marker)
	end := strings.Index(html[start:], ";</script>")
	if end < 0 {
		t.Fatal("embedded report data is not closed")
	}
	if err := json.Unmarshal([]byte(html[start:start+end]), &got); err != nil {
		t.Fatal(err)
	}
	var summary map[string]any
	if err := json.Unmarshal(mustRead(t, filepath.Join(report, "report.json")), &summary); err != nil {
		t.Fatal(err)
	}
	if _, ok := summary["cases"]; ok {
		t.Fatal("report.json should contain only compact navigation metadata")
	}
	if _, ok := summary["stats"]; !ok {
		t.Fatal("compact report summary is missing stats")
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
	if !strings.Contains(html, "build-version") {
		t.Fatal("version footer missing")
	}
	css := string(mustRead(t, filepath.Join(report, "app.css")))
	if strings.Contains(css, "/* Attachments") {
		t.Fatal("CSS comments were not removed")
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

func TestLargeTextAttachmentIsNotEmbedded(t *testing.T) {
	root := t.TempDir()
	results, report := filepath.Join(root, "results"), filepath.Join(root, "report")
	if err := os.MkdirAll(results, 0755); err != nil {
		t.Fatal(err)
	}
	large := strings.Repeat("x", maxInlineTextBytes+1)
	if err := os.WriteFile(filepath.Join(results, "large.log"), []byte(large), 0644); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{
		"uuid": "large-case", "name": "large attachment", "status": "passed",
		"attachments": []any{map[string]string{"name": "large log", "source": "large.log", "type": "text/plain"}},
	}
	b, _ := json.Marshal(payload)
	if err := os.WriteFile(filepath.Join(results, "large-result.json"), b, 0644); err != nil {
		t.Fatal(err)
	}
	if err := Generate(results, report); err != nil {
		t.Fatal(err)
	}
	var got Report
	html := string(mustRead(t, filepath.Join(report, "index.html")))
	start := strings.Index(html, "window.REPORT_DATA=") + len("window.REPORT_DATA=")
	end := strings.Index(html[start:], ";</script>")
	if err := json.Unmarshal([]byte(html[start:start+end]), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Cases) != 1 || got.Cases[0].Attachments[0].Content != "" {
		t.Fatal("large text attachment should not be embedded in HTML")
	}
	if _, err := os.Stat(filepath.Join(report, got.Cases[0].Attachments[0].Source)); err != nil {
		t.Fatalf("large attachment file should remain available: %v", err)
	}
}

func TestMinifyCSSPreservesStringsAndSelectorSpacing(t *testing.T) {
	input := []byte(`/* comment */ .item > .value, body.dark { content: "a  b"; color: red; }`)
	got := string(minifyCSS(input))
	for _, want := range []string{`.item > .value`, `body.dark`, `content: "a  b"`, `color: red`} {
		if !strings.Contains(got, want) {
			t.Fatalf("minified CSS lost %q: %s", want, got)
		}
	}
	if strings.Contains(got, "comment") {
		t.Fatal("CSS comment was not removed")
	}
}

func TestStatusBadgesCoverAllResultStates(t *testing.T) {
	js, err := assets.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := assets.ReadFile("web/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"passed", "failed", "broken", "skipped", "unknown"} {
		if !strings.Contains(string(js), "status-"+status) && !strings.Contains(string(js), "'"+status+"'") {
			t.Fatalf("JS status badge missing: %s", status)
		}
		if status != "unknown" && !strings.Contains(string(css), ".status-badge.status-"+status) {
			t.Fatalf("CSS status style missing: %s", status)
		}
	}
}

func TestHistoryFlakyDevicesAndSummary(t *testing.T) {
	root := t.TempDir()
	results := filepath.Join(root, "results")
	report := filepath.Join(root, "report")
	if err := os.MkdirAll(results, 0755); err != nil {
		t.Fatal(err)
	}
	statuses := []string{"passed", "failed", "passed"}
	for i, status := range statuses {
		payload := map[string]any{
			"uuid": "case-1", "name": "login", "fullName": "auth.login", "status": status,
			"start": int64(1000 + i*10000), "stop": int64(1800 + i*10000),
			"labels": []map[string]string{{"name": "deviceIp", "value": "192.168.1.20"}, {"name": "deviceModel", "value": "Redmi 8"}},
		}
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(results, "case-1-result.json"), b, 0644); err != nil {
			t.Fatal(err)
		}
		if err := Generate(results, report); err != nil {
			t.Fatal(err)
		}
	}
	deviceData := `{"devices":[{"id":"phone-1","name":"Test Phone","ip":"192.168.1.20","model":"Redmi 8","androidVersion":"11","batteryPercent":76,"temperatureC":33.5,"adbConnected":true,"offlineCount":1}]}`
	if err := os.WriteFile(filepath.Join(results, "goreport-devices.json"), []byte(deviceData), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Generate(results, report); err != nil {
		t.Fatal(err)
	}
	var got Report
	html := string(mustRead(t, filepath.Join(report, "index.html")))
	start := strings.Index(html, "window.REPORT_DATA=") + len("window.REPORT_DATA=")
	end := strings.Index(html[start:], ";</script>")
	if start < len("window.REPORT_DATA=") || end < 0 {
		t.Fatal("embedded report data missing")
	}
	if err := json.Unmarshal([]byte(html[start:start+end]), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.History) != 3 {
		t.Fatalf("expected 3 history summaries, got %d", len(got.History))
	}
	if len(got.History[0].Cases) != 0 {
		t.Fatal("case history must not be duplicated into index.html")
	}
	if len(got.Flaky) != 1 || got.Flaky[0].Key != "auth.login" {
		t.Fatalf("unexpected flaky analysis: %#v", got.Flaky)
	}
	if len(got.Devices) != 1 || got.Devices[0].BatteryPercent == nil || *got.Devices[0].BatteryPercent != 76 {
		t.Fatalf("unexpected device health: %#v", got.Devices)
	}
	if len(got.Summary) == 0 {
		t.Fatal("automatic summary is missing")
	}
	var history []HistoryRun
	if err := json.Unmarshal(mustRead(t, filepath.Join(report, "history.json")), &history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 3 || len(history[0].Cases) != 1 {
		t.Fatal("compact external history should retain case metadata for flaky analysis")
	}
}

func TestNormalizeRunningStepAsInterrupted(t *testing.T) {
	steps := []Step{{Name: "currently executing", Status: "passed", Stage: "running", Start: 1000}}
	got := normalizeSteps(steps)
	if got[0].Status != "broken" {
		t.Fatalf("running step status = %q, want broken", got[0].Status)
	}
	if got[0].Stage != "interrupted" {
		t.Fatalf("running step stage = %q, want interrupted", got[0].Stage)
	}
	if got[0].Error == "" {
		t.Fatal("interrupted step should explain why it did not finish")
	}
}
