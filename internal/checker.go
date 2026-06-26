package internal

// Severity 用來分類比對 env 檔時發現的 Issue。
type Severity string

const (
	// SeverityMissing 表示 example 宣告了某 key，但 .env 完全沒有。
	SeverityMissing Severity = "missing"
	// SeverityEmpty 表示 .env 有此 key，但其 value 為空字串。
	SeverityEmpty Severity = "empty"
	// SeverityExtra 表示 .env 有此 key，但 example 沒有宣告。
	SeverityExtra Severity = "extra"
	// SeverityOK 表示 .env 有此 key 且 value 非空。
	SeverityOK Severity = "ok"
)

// Issue 代表單一 key 的比對結果。
type Issue struct {
	Key      string   `json:"key"`
	Severity Severity `json:"severity"`
}

// Check 將 example 檔與實際的 env 檔比對並回傳 issue 清單。當 strict 為 true 時，
// 出現在 .env 但不在 example 的 key 會以 SeverityExtra 回報。
//
// 輸出順序為先依 example 順序，再附上 .env 順序中的 extra key。
func Check(example, env *EnvFile, strict bool) []Issue {
	var issues []Issue

	for _, key := range example.Order {
		switch {
		case !env.Has(key):
			issues = append(issues, Issue{Key: key, Severity: SeverityMissing})
		case env.Values[key] == "":
			issues = append(issues, Issue{Key: key, Severity: SeverityEmpty})
		default:
			issues = append(issues, Issue{Key: key, Severity: SeverityOK})
		}
	}

	if strict {
		for _, key := range env.Order {
			if !example.Has(key) {
				issues = append(issues, Issue{Key: key, Severity: SeverityExtra})
			}
		}
	}

	return issues
}

// HasMissing 回報是否存在 missing 的 key，用來決定程式的 exit code。
func HasMissing(issues []Issue) bool {
	for _, issue := range issues {
		if issue.Severity == SeverityMissing {
			return true
		}
	}
	return false
}
