// Package reportengine converts Allure 2 result JSON into a self-contained static Gouia report.
package reportengine

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed web/app.css web/app.js
var assets embed.FS

// Build metadata is injected by Makefile through -ldflags.
var (
	Version   = "dev"
	GitCommit = ""
	BuildDate = ""
)

type Label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

const maxInlineTextBytes = 64 * 1024

type Attachment struct {
	Name    string `json:"name,omitempty"`
	Source  string `json:"source,omitempty"`
	Type    string `json:"type,omitempty"`
	Content string `json:"content,omitempty"`
	Size    int64  `json:"size,omitempty"`
}
type StatusDetails struct {
	Message string `json:"message,omitempty"`
	Trace   string `json:"trace,omitempty"`
}
type Step struct {
	Name          string         `json:"name"`
	Status        string         `json:"status,omitempty"`
	Stage         string         `json:"stage,omitempty"`
	Start         int64          `json:"start,omitempty"`
	Stop          int64          `json:"stop,omitempty"`
	Duration      int64          `json:"duration,omitempty"`
	Error         string         `json:"error,omitempty"`
	StatusDetails *StatusDetails `json:"statusDetails,omitempty"`
	Steps         []Step         `json:"steps,omitempty"`
	Attachments   []Attachment   `json:"attachments,omitempty"`
}
type Case struct {
	ID             string       `json:"id,omitempty"`
	Name           string       `json:"name"`
	FullName       string       `json:"fullName,omitempty"`
	Status         string       `json:"status"`
	Stage          string       `json:"stage,omitempty"`
	Start          int64        `json:"start,omitempty"`
	Stop           int64        `json:"stop,omitempty"`
	Duration       int64        `json:"duration,omitempty"`
	Suite          string       `json:"suite,omitempty"`
	ParentSuite    string       `json:"parentSuite,omitempty"`
	Package        string       `json:"package,omitempty"`
	Feature        string       `json:"feature,omitempty"`
	Host           string       `json:"host,omitempty"`
	Device         string       `json:"device,omitempty"`
	DeviceIP       string       `json:"deviceIp,omitempty"`
	DeviceModel    string       `json:"deviceModel,omitempty"`
	AndroidVersion string       `json:"androidVersion,omitempty"`
	Error          string       `json:"error,omitempty"`
	Trace          string       `json:"trace,omitempty"`
	Labels         []Label      `json:"labels,omitempty"`
	Steps          []Step       `json:"steps,omitempty"`
	Attachments    []Attachment `json:"attachments,omitempty"`
}
type Stats struct {
	Total   int     `json:"total"`
	Passed  int     `json:"passed,omitempty"`
	Failed  int     `json:"failed,omitempty"`
	Broken  int     `json:"broken,omitempty"`
	Skipped int     `json:"skipped,omitempty"`
	Unknown int     `json:"unknown,omitempty"`
	Rate    float64 `json:"rate,omitempty"`
}
type HistoryCase struct {
	Key      string `json:"key"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Duration int64  `json:"duration,omitempty"`
	Device   string `json:"device,omitempty"`
}
type HistoryRun struct {
	Fingerprint string        `json:"fingerprint"`
	GeneratedAt time.Time     `json:"generatedAt"`
	Start       int64         `json:"start,omitempty"`
	Stop        int64         `json:"stop,omitempty"`
	Duration    int64         `json:"duration,omitempty"`
	Stats       Stats         `json:"stats"`
	Cases       []HistoryCase `json:"cases,omitempty"`
}
type FlakyCase struct {
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	Runs      int     `json:"runs"`
	Passed    int     `json:"passed"`
	Failed    int     `json:"failed"`
	Stability float64 `json:"stability"`
}
type DeviceHealth struct {
	ID             string   `json:"id,omitempty"`
	Name           string   `json:"name,omitempty"`
	IP             string   `json:"ip,omitempty"`
	Model          string   `json:"model,omitempty"`
	AndroidVersion string   `json:"androidVersion,omitempty"`
	BatteryPercent *int     `json:"batteryPercent,omitempty"`
	TemperatureC   *float64 `json:"temperatureC,omitempty"`
	ADBConnected   *bool    `json:"adbConnected,omitempty"`
	OfflineCount   int      `json:"offlineCount,omitempty"`
	Tests          int      `json:"tests,omitempty"`
	Passed         int      `json:"passed,omitempty"`
	Failed         int      `json:"failed,omitempty"`
	UpdatedAt      string   `json:"updatedAt,omitempty"`
}
type Report struct {
	Title       string            `json:"title"`
	Version     string            `json:"version"`
	GitCommit   string            `json:"gitCommit"`
	BuildDate   string            `json:"buildDate"`
	GeneratedAt time.Time         `json:"generatedAt"`
	Start       int64             `json:"start"`
	Stop        int64             `json:"stop"`
	Duration    int64             `json:"duration"`
	Stats       Stats             `json:"stats"`
	Cases       []Case            `json:"cases"`
	Environment map[string]string `json:"environment,omitempty"`
	Executor    map[string]any    `json:"executor,omitempty"`
	Categories  []map[string]any  `json:"categories,omitempty"`
	History     []HistoryRun      `json:"history,omitempty"`
	Flaky       []FlakyCase       `json:"flaky,omitempty"`
	Devices     []DeviceHealth    `json:"devices,omitempty"`
	Summary     []string          `json:"summary,omitempty"`
}

type allureResult struct {
	UUID          string         `json:"uuid"`
	Name          string         `json:"name"`
	FullName      string         `json:"fullName"`
	Status        string         `json:"status"`
	Stage         string         `json:"stage"`
	Start         int64          `json:"start"`
	Stop          int64          `json:"stop"`
	StatusDetails *StatusDetails `json:"statusDetails"`
	Labels        []Label        `json:"labels"`
	Steps         []Step         `json:"steps"`
	Attachments   []Attachment   `json:"attachments"`
}

// Generate reads Allure result files and stores history beside the generated report.
func Generate(resultsDir, reportDir string) error {
	return GenerateWithHistory(resultsDir, reportDir, reportDir)
}

// GenerateWithHistory allows history to survive clean/recreated report output directories.
func GenerateWithHistory(resultsDir, reportDir, historyDir string) error {
	if strings.TrimSpace(historyDir) == "" {
		historyDir = reportDir
	}
	entries, err := os.ReadDir(resultsDir)
	if err != nil {
		return fmt.Errorf("read allure results: %w", err)
	}
	r := Report{Title: "Gouia 自动化测试报告", Version: Version, GitCommit: GitCommit, BuildDate: BuildDate, GeneratedAt: time.Now(), Environment: map[string]string{}, Executor: map[string]any{}}
	if r.Version == "" {
		r.Version = "dev"
	}
	if r.BuildDate == "" {
		r.BuildDate = time.Now().Format("2006.01.02")
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "-result.json") {
			continue
		}
		b, er := os.ReadFile(filepath.Join(resultsDir, e.Name()))
		if er != nil {
			return er
		}
		var raw allureResult
		if er = json.Unmarshal(b, &raw); er != nil {
			return fmt.Errorf("parse %s: %w", e.Name(), er)
		}
		var errorMessage, errorTrace string
		if raw.StatusDetails != nil {
			errorMessage, errorTrace = raw.StatusDetails.Message, raw.StatusDetails.Trace
		}
		c := Case{ID: raw.UUID, Name: raw.Name, FullName: raw.FullName, Status: normalizeStatus(raw.Status), Stage: raw.Stage, Start: raw.Start, Stop: raw.Stop, Duration: max64(0, raw.Stop-raw.Start), Error: errorMessage, Trace: errorTrace, Labels: raw.Labels, Steps: raw.Steps, Attachments: raw.Attachments}
		for _, l := range raw.Labels {
			switch strings.ToLower(l.Name) {
			case "suite":
				c.Suite = l.Value
			case "parentsuite":
				c.ParentSuite = l.Value
			case "package":
				c.Package = l.Value
			case "host", "thread":
				if c.Host == "" {
					c.Host = l.Value
				}
			case "feature":
				c.Feature = l.Value
			case "device", "devicename":
				c.Device = l.Value
			case "deviceip", "ip":
				c.DeviceIP = l.Value
			case "devicemodel", "model":
				c.DeviceModel = l.Value
			case "androidversion", "android_version":
				c.AndroidVersion = l.Value
			}
		}
		if c.Suite == "" {
			c.Suite = "未分类"
		}
		if c.Name == "" {
			c.Name = "未命名用例"
		}
		c.Steps = normalizeSteps(c.Steps)
		copyCaseAttachments(resultsDir, reportDir, &c)
		r.Cases = append(r.Cases, c)
	}
	for _, c := range r.Cases {
		r.Stats.Total++
		switch c.Status {
		case "passed":
			r.Stats.Passed++
		case "failed":
			r.Stats.Failed++
		case "broken":
			r.Stats.Broken++
		case "skipped":
			r.Stats.Skipped++
		default:
			r.Stats.Unknown++
		}
		if c.Start > 0 && (r.Start == 0 || c.Start < r.Start) {
			r.Start = c.Start
		}
		if c.Stop > r.Stop {
			r.Stop = c.Stop
		}
	}
	if r.Stats.Total > 0 {
		r.Stats.Rate = float64(r.Stats.Passed) * 100 / float64(r.Stats.Total)
	}
	r.Duration = max64(0, r.Stop-r.Start)
	readJSON(filepath.Join(resultsDir, "environment.json"), &r.Environment)
	if len(r.Environment) == 0 {
		r.Environment = readProperties(filepath.Join(resultsDir, "environment.properties"))
	}
	readJSON(filepath.Join(resultsDir, "executor.json"), &r.Executor)
	readJSON(filepath.Join(resultsDir, "categories.json"), &r.Categories)
	readDeviceHealth(filepath.Join(resultsDir, "goreport-devices.json"), &r.Devices)
	sort.SliceStable(r.Cases, func(i, j int) bool { return r.Cases[i].Start < r.Cases[j].Start })
	mergeCaseDeviceStats(r.Cases, &r.Devices)
	allHistory := updateHistory(historyDir, r)
	r.Flaky = detectFlaky(allHistory)
	r.History = historySummaries(allHistory)
	r.Summary = buildSummary(r)
	return writeReport(reportDir, r)
}

// History stores compact per-case metadata outside the report payload. Re-generating
// the same input is idempotent; only the latest ten report runs are retained.
func updateHistory(historyDir string, r Report) []HistoryRun {
	var history []HistoryRun
	b, err := os.ReadFile(filepath.Join(historyDir, "history.json"))
	if err == nil {
		_ = json.Unmarshal(b, &history)
	}
	run := HistoryRun{GeneratedAt: r.GeneratedAt, Start: r.Start, Stop: r.Stop, Duration: r.Duration, Stats: r.Stats}
	for _, c := range r.Cases {
		key := c.FullName
		if key == "" {
			key = c.Name
		}
		device := c.Device
		if device == "" {
			device = c.DeviceModel
		}
		if device == "" {
			device = c.DeviceIP
		}
		run.Cases = append(run.Cases, HistoryCase{Key: key, Name: c.Name, Status: c.Status, Duration: c.Duration, Device: device})
	}
	fingerprintData, _ := json.Marshal(struct {
		Start, Stop int64
		Stats       Stats
		Cases       []HistoryCase
	}{r.Start, r.Stop, r.Stats, run.Cases})
	sum := sha256.Sum256(fingerprintData)
	run.Fingerprint = hex.EncodeToString(sum[:])
	if len(history) == 0 || history[len(history)-1].Fingerprint != run.Fingerprint {
		history = append(history, run)
	}
	if len(history) > 10 {
		history = history[len(history)-10:]
	}
	if len(history) > 0 {
		if data, e := json.Marshal(history); e == nil {
			_ = os.MkdirAll(historyDir, 0755)
			tmp := filepath.Join(historyDir, "history.json.tmp")
			if os.WriteFile(tmp, data, 0644) == nil {
				_ = os.Rename(tmp, filepath.Join(historyDir, "history.json"))
			}
		}
	}
	return history
}

func historySummaries(history []HistoryRun) []HistoryRun {
	out := make([]HistoryRun, 0, len(history))
	for _, run := range history {
		run.Cases = nil
		out = append(out, run)
	}
	return out
}

func detectFlaky(history []HistoryRun) []FlakyCase {
	type aggregate struct {
		name                 string
		runs, passed, failed int
	}
	all := map[string]*aggregate{}
	// Only inspect the most recent ten runs, and only cases that actually ran.
	start := 0
	if len(history) > 10 {
		start = len(history) - 10
	}
	for _, run := range history[start:] {
		for _, c := range run.Cases {
			a := all[c.Key]
			if a == nil {
				a = &aggregate{name: c.Name}
				all[c.Key] = a
			}
			a.runs++
			if c.Status == "passed" {
				a.passed++
			} else if c.Status == "failed" || c.Status == "broken" {
				a.failed++
			}
		}
	}
	out := make([]FlakyCase, 0)
	for key, a := range all {
		if a.runs >= 3 && a.passed > 0 && a.failed > 0 {
			out = append(out, FlakyCase{Key: key, Name: a.name, Runs: a.runs, Passed: a.passed, Failed: a.failed, Stability: float64(a.passed) * 100 / float64(a.runs)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Failed > out[j].Failed })
	return out
}

func readDeviceHealth(path string, devices *[]DeviceHealth) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var wrapper struct {
		Devices []DeviceHealth `json:"devices"`
	}
	if json.Unmarshal(b, &wrapper) == nil && len(wrapper.Devices) > 0 {
		*devices = append(*devices, wrapper.Devices...)
		return
	}
	var list []DeviceHealth
	if json.Unmarshal(b, &list) == nil {
		*devices = append(*devices, list...)
	}
}

func mergeCaseDeviceStats(cases []Case, devices *[]DeviceHealth) {
	idx := map[string]int{}
	providedStats := map[int]bool{}
	for i := range *devices {
		d := &(*devices)[i]
		key := deviceKey(d.IP, d.ID, d.Model, d.Name)
		if key != "" {
			idx[key] = i
		}
		providedStats[i] = d.Tests > 0 || d.Passed > 0 || d.Failed > 0
	}
	for _, c := range cases {
		name := c.Device
		if name == "" {
			name = c.DeviceModel
		}
		if name == "" {
			name = c.DeviceIP
		}
		if name == "" && c.DeviceIP == "" {
			continue
		}
		key := deviceKey(c.DeviceIP, name, c.DeviceModel)
		i, ok := idx[key]
		if !ok {
			d := DeviceHealth{ID: name, Name: name, IP: c.DeviceIP, Model: c.DeviceModel, AndroidVersion: c.AndroidVersion}
			*devices = append(*devices, d)
			i = len(*devices) - 1
			idx[key] = i
		}
		d := &(*devices)[i]
		if providedStats[i] {
			continue
		}
		d.Tests++
		if c.Status == "passed" {
			d.Passed++
		} else if c.Status == "failed" || c.Status == "broken" {
			d.Failed++
		}
	}
}
func deviceKey(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.ToLower(strings.TrimSpace(v))
		}
	}
	return ""
}

func buildSummary(r Report) []string {
	var out []string
	if r.Stats.Total == 0 {
		return []string{"本次报告没有可统计的测试用例。"}
	}
	out = append(out, fmt.Sprintf("本次共执行 %d 个用例，通过 %d 个，通过率 %.1f%%。", r.Stats.Total, r.Stats.Passed, r.Stats.Rate))
	if r.Stats.Failed+r.Stats.Broken > 0 {
		out = append(out, fmt.Sprintf("失败 %d 个、异常 %d 个，建议优先检查失败用例及其错误附件。", r.Stats.Failed, r.Stats.Broken))
	} else {
		out = append(out, "本次没有失败或异常用例。")
	}
	if len(r.History) > 1 {
		prev := r.History[len(r.History)-2].Stats
		delta := r.Stats.Rate - prev.Rate
		out = append(out, fmt.Sprintf("相比上次报告，通过率%s%.1f 个百分点。", sign(delta), absFloat(delta)))
	}
	if len(r.Flaky) > 0 {
		out = append(out, fmt.Sprintf("最近历史中发现 %d 个疑似偶发失败用例，建议复测确认。", len(r.Flaky)))
	}
	if len(r.Devices) > 0 {
		disconnected := 0
		for _, d := range r.Devices {
			if d.ADBConnected != nil && !*d.ADBConnected {
				disconnected++
			}
		}
		if disconnected > 0 {
			out = append(out, fmt.Sprintf("有 %d 台设备当前 ADB 未连接，请检查设备在线状态。", disconnected))
		}
	}
	return out
}
func sign(v float64) string {
	if v > 0 {
		return "+"
	}
	if v < 0 {
		return "-"
	}
	return ""
}
func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func normalizeStatus(s string) string {
	switch strings.ToLower(s) {
	case "passed", "failed", "broken", "skipped":
		return strings.ToLower(s)
	default:
		return "unknown"
	}
}
func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
func readJSON(path string, v any) {
	b, e := os.ReadFile(path)
	if e == nil {
		_ = json.Unmarshal(b, v)
	}
}
func normalizeSteps(steps []Step) []Step {
	for i := range steps {
		if steps[i].Error == "" && steps[i].StatusDetails != nil {
			steps[i].Error = steps[i].StatusDetails.Message
		}
		// Allure/Gouia 超时快照可能包含尚未正常结束的 running 步骤。
		// 保留该步骤并标记为 broken，避免报告中看起来像通过或无状态。
		if strings.EqualFold(steps[i].Stage, "running") {
			steps[i].Status = "broken"
			steps[i].Stage = "interrupted"
			if steps[i].Error == "" {
				steps[i].Error = "步骤随任务超时中断，未正常结束"
			}
		}
		if steps[i].Duration == 0 && steps[i].Start > 0 && steps[i].Stop >= steps[i].Start {
			steps[i].Duration = steps[i].Stop - steps[i].Start
		}
		steps[i].Steps = normalizeSteps(steps[i].Steps)
	}
	return steps
}

func copyCaseAttachments(src, dst string, c *Case) {
	copyAttachments(src, dst, c.Attachments)
	copyStepAttachments(src, dst, c.Steps)
}

func copyStepAttachments(src, dst string, steps []Step) {
	for i := range steps {
		copyAttachments(src, dst, steps[i].Attachments)
		copyStepAttachments(src, dst, steps[i].Steps)
	}
}

func copyAttachments(src, dst string, attachments []Attachment) {
	for i := range attachments {
		a := &attachments[i]
		if a.Source == "" {
			continue
		}
		// Allure 的 source 是结果目录内的相对文件名；只取文件名，阻止路径穿越。
		clean := filepath.Base(filepath.Clean(a.Source))
		if clean == "." || clean == string(filepath.Separator) {
			continue
		}
		from := filepath.Join(src, clean)
		targetDir := filepath.Join(dst, "data", "attachments")
		if os.MkdirAll(targetDir, 0755) != nil {
			continue
		}
		to := filepath.Join(targetDir, clean)
		if copyFile(from, to) == nil {
			a.Source = "data/attachments/" + clean
			if info, err := os.Stat(to); err == nil {
				a.Size = info.Size()
			}
			// 日志、文本和 HTML 布局直接嵌入报告数据，详情页可展开查看，不必跳转。
			if isInlineText(a.Type) && a.Size <= maxInlineTextBytes {
				if content, err := os.ReadFile(to); err == nil {
					a.Content = string(content)
				}
			}
		}
	}
}

func isInlineText(contentType string) bool {
	t := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	return strings.HasPrefix(t, "text/") || t == "application/json" || t == "application/xml" || t == "application/javascript"
}

func readProperties(path string) map[string]string {
	b, err := os.ReadFile(path)
	if err != nil {
		return map[string]string{}
	}
	out := make(map[string]string)
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		i := strings.IndexAny(line, "=:")
		if i <= 0 {
			continue
		}
		key, value := strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
		if key != "" {
			out[key] = value
		}
	}
	return out
}

func copyFile(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.Create(dst)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	ce := out.Close()
	if e != nil {
		return e
	}
	return ce
}

// minifyCSS removes comments and redundant whitespace without changing quoted strings
// or meaningful descendant-selector spaces.
func minifyCSS(src []byte) []byte {
	var out strings.Builder
	out.Grow(len(src))
	var quote byte
	escaped, inComment, pendingSpace := false, false, false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inComment {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inComment = false
				i++
			}
			continue
		}
		if quote != 0 {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '*' {
			inComment = true
			i++
			continue
		}
		if c == '\'' || c == '"' {
			if pendingSpace && out.Len() > 0 {
				out.WriteByte(' ')
			}
			pendingSpace = false
			quote = c
			out.WriteByte(c)
			continue
		}
		if c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\f' {
			pendingSpace = true
			continue
		}
		if pendingSpace && out.Len() > 0 {
			out.WriteByte(' ')
		}
		pendingSpace = false
		out.WriteByte(c)
	}
	return []byte(strings.TrimSpace(out.String()))
}

func writeReport(dir string, r Report) error {
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	for _, name := range []string{"app.css", "app.js"} {
		b, e := assets.ReadFile("web/" + name)
		if e != nil {
			return e
		}
		if name == "app.css" {
			b = minifyCSS(b)
		}
		if e = os.WriteFile(filepath.Join(dir, name), b, 0644); e != nil {
			return e
		}
	}
	data, e := json.Marshal(r)
	if e != nil {
		return e
	}
	// Keep only compact navigation metadata in report.json. Full case/step/attachment
	// data is embedded once in index.html so file:// offline viewing still works.
	summary := struct {
		Title       string    `json:"title"`
		GeneratedAt time.Time `json:"generatedAt"`
		Start       int64     `json:"start,omitempty"`
		Stop        int64     `json:"stop,omitempty"`
		Duration    int64     `json:"duration,omitempty"`
		Stats       Stats     `json:"stats"`
	}{r.Title, r.GeneratedAt, r.Start, r.Stop, r.Duration, r.Stats}
	summaryData, e := json.Marshal(summary)
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "report.json"), summaryData, 0644); e != nil {
		return e
	}
	f, e := os.Create(filepath.Join(dir, "index.html"))
	if e != nil {
		return e
	}
	defer f.Close()
	_, e = io.WriteString(f, htmlPage)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(f, "<script>window.REPORT_DATA=%s;</script><script src=\"app.js\"></script></body></html>", template.JS(string(data)))
	return e
}

const htmlPage = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light dark"><title>Gouia 测试报告</title><link rel="stylesheet" href="app.css"></head><body><div class="shell"><aside class="sidebar" id="sidebar"><div class="brand"><span class="brand-mark">G</span><span>Gouia <small>TEST REPORT</small></span></div><nav id="nav"><a class="active" href="#overview" data-page="overview">⌂ 总览</a><a href="#categories" data-page="categories">⚑ 类别</a><a href="#suites" data-page="suites">▣ 测试套件</a><a href="#graph" data-page="graph">▥ 图表</a><a href="#timeline" data-page="timeline">◷ 时间线</a><a href="#behaviors" data-page="behaviors">☷ 功能</a><a href="#packages" data-page="packages">▤ 包</a><a href="#environment" data-page="environment">⌘ 环境</a><a href="#history" data-page="history">↗ 历史对比</a><a href="#stability" data-page="stability">◈ 稳定性</a><a href="#devices" data-page="devices">▣ 设备健康</a></nav><div class="side-bottom"><button id="themeBtn" class="side-action">◐ <span>切换主题</span></button><div class="side-foot">Powered by Go · No Java</div></div></aside><main class="main"><header class="topbar"><button class="mobile-menu" id="menuBtn" type="button" aria-label="打开导航菜单" aria-expanded="false">☰</button><div><div class="eyebrow">GOUIA TEST REPORT</div><h1 id="reportTitle">测试报告</h1></div><div class="top-actions"><span class="live-dot">报告已生成</span><button class="icon-btn" id="printBtn">⇩</button></div></header>
<section id="overview" class="page active"><div class="panel widget auto-summary"><div class="widget-title">自动测试总结</div><div id="autoSummary" class="auto-summary-content"></div></div><div class="dashboard-grid"><div class="dashboard-col"><article class="panel widget summary-widget"><div class="widget-title">执行摘要</div><div class="summary-layout"><div><h2 id="reportTitleInline">自动化测试报告</h2><div class="muted" id="dateRange"></div><div class="summary-total"><strong id="total">0</strong><span>测试用例</span></div><div class="summary-duration" id="duration">执行耗时 —</div></div><div class="donut-wrap"><div class="donut" id="donut"><div><strong id="rate">0%</strong><small>通过率</small></div></div></div></div><div class="legend" id="legend"></div><div class="summary-stats"><div><b id="passed">0</b><span>通过</span></div><div><b id="failed">0</b><span>失败</span></div><div><b id="broken">0</b><span>异常</span></div><div><b id="skipped">0</b><span>跳过</span></div></div></article><article class="panel widget"><div class="widget-title">测试套件 <small id="suiteCount"></small></div><div id="suitePreview" class="widget-table"></div><button class="widget-more" data-goto="suites">显示所有</button></article><article class="panel widget"><div class="widget-title">环境</div><div id="envPreview" class="widget-table"></div><button class="widget-more" data-goto="environment">显示所有</button></article><article class="panel widget"><div class="widget-title">功能场景 <small id="behaviorCount"></small></div><div id="behaviorPreview" class="widget-table"></div><button class="widget-more" data-goto="behaviors">显示所有</button></article></div><div class="dashboard-col"><article class="panel widget"><div class="widget-title">趋势</div><div id="trendPreview" class="trend-list"></div></article><article class="panel widget"><div class="widget-title">类别 <small id="categoryCount"></small></div><div id="categoryPreview" class="widget-table"></div><button class="widget-more" data-goto="categories">显示所有</button></article><article class="panel widget"><div class="widget-title">运行器</div><div id="executorPreview" class="widget-table"></div></article></div></div><div class="section-head"><div><div class="eyebrow">LATEST RESULTS</div><h2>最近执行用例</h2></div><button class="text-btn" data-goto="suites">查看全部 →</button></div><div class="panel table-panel"><div class="table-toolbar"><div class="search"><input id="quickSearch" placeholder="搜索测试用例、设备或错误..."></div><select id="quickStatus"><option value="all">全部状态</option><option value="passed">通过</option><option value="failed">失败</option><option value="broken">异常</option><option value="skipped">跳过</option></select></div><div id="recentCases"></div></div></section>
<section id="suites" class="page"><div class="section-head"><div><div class="eyebrow">SUITES</div><h2>测试套件</h2><p class="muted">按套件层级浏览用例，展开用例查看步骤、错误和附件</p></div></div><div class="panel suite-panel"><div class="table-toolbar"><div class="search"><input id="caseSearch" placeholder="搜索用例名称、套件、主机、错误..."></div><select id="caseStatus"><option value="all">全部状态</option><option value="passed">通过</option><option value="failed">失败</option><option value="broken">异常</option><option value="skipped">跳过</option></select><button id="expandAll" class="text-btn">全部展开</button><button id="collapseAll" class="text-btn">全部折叠</button></div><div id="suiteTree" class="suite-tree"></div></div></section>
<section id="categories" class="page"><div class="section-head"><h2>失败类别</h2></div><div id="categoryCards" class="category-grid"></div></section><section id="graph" class="page"><div class="section-head"><h2>执行图表</h2></div><div class="two-col"><article class="panel"><h3>用例状态</h3><div id="graphBars" class="status-bars large"></div></article><article class="panel"><h3>耗时最长的用例</h3><div id="durationBars" class="duration-bars"></div></article></div><article class="panel chart-panel"><h3>用例执行时间分布</h3><div id="timelineChart" class="mini-timeline"></div></article></section><section id="timeline" class="page"><div class="section-head"><h2>执行时间线</h2></div><div class="panel timeline-panel" id="timelineList"></div></section><section id="behaviors" class="page"><div class="section-head"><h2>功能场景</h2></div><div class="panel suite-panel"><div id="behaviorTree" class="suite-tree"></div></div></section><section id="packages" class="page"><div class="section-head"><h2>包</h2></div><div class="panel suite-panel"><div id="packageTree" class="suite-tree"></div></div></section><section id="environment" class="page"><div class="section-head"><h2>运行环境</h2></div><div class="two-col"><article class="panel"><h3>环境变量</h3><div id="envAll" class="kv-list"></div></article><article class="panel"><h3>执行器信息</h3><div id="executor" class="kv-list"></div></article></div></section><section id="history" class="page"><div class="section-head"><h2>历史报告对比</h2></div><div class="panel widget"><div id="historyCompare" class="history-list"></div></div></section><section id="stability" class="page"><div class="section-head"><h2>测试稳定性</h2><p class="muted">最近最多 10 次报告；至少执行 3 次且状态发生过成功/失败切换才标记为疑似偶发失败。</p></div><div class="panel widget"><div id="flakyList" class="history-list"></div></div></section><section id="devices" class="page"><div class="section-head"><h2>Android 设备健康度</h2><p class="muted">设备电量、温度和 ADB 状态来自 goreport-devices.json；用例设备统计可由 Allure 标签自动汇总。</p></div><div id="deviceList" class="device-grid"></div></section><footer><span class="build-version" id="buildVersion">goreport</span><span class="build-meta" id="buildMeta">纯 Go 生成 · 静态 HTML · 无 Java 依赖</span></footer></main></div><div id="toast" class="toast"></div>`
