package internal

import (
	"encoding/json"
	"fmt"
	"io"
)

// 終端報表所使用的 ANSI 色碼。
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorYellow = "\033[33m"
	colorGreen  = "\033[32m"
	colorCyan   = "\033[36m"
)

// ReportJSON 將 issues 以 {"key","severity"} 物件組成的 JSON 陣列輸出。
func ReportJSON(w io.Writer, issues []Issue) error {
	if issues == nil {
		issues = []Issue{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(issues)
}

// ReportText 以人類易讀、帶 ANSI 彩色的方式輸出 issue 報表。
func ReportText(w io.Writer, issues []Issue) {
	if len(issues) == 0 {
		fmt.Fprintf(w, "%s✓ no variables to check%s\n", colorGreen, colorReset)
		return
	}

	for _, issue := range issues {
		symbol, color, label := decorate(issue.Severity)
		fmt.Fprintf(w, "%s%s %s%s %s\n", color, symbol, issue.Key, colorReset, label)
	}

	fmt.Fprintln(w, summarize(issues))
}

// decorate 回傳對應 severity 的符號、色碼與標籤文字。
func decorate(s Severity) (symbol, color, label string) {
	switch s {
	case SeverityMissing:
		return "✗", colorRed, "missing"
	case SeverityEmpty:
		return "⚠", colorYellow, "empty"
	case SeverityExtra:
		return "⚠", colorCyan, "extra"
	default:
		return "✓", colorGreen, "ok"
	}
}

// summarize 彙整各 severity 的數量，組成單行的統計摘要。
func summarize(issues []Issue) string {
	var ok, missing, empty, extra int
	for _, issue := range issues {
		switch issue.Severity {
		case SeverityMissing:
			missing++
		case SeverityEmpty:
			empty++
		case SeverityExtra:
			extra++
		default:
			ok++
		}
	}
	return fmt.Sprintf("\n%d ok, %s%d missing%s, %s%d empty%s, %s%d extra%s",
		ok,
		colorRed, missing, colorReset,
		colorYellow, empty, colorReset,
		colorCyan, extra, colorReset,
	)
}
