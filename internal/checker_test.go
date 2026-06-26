package internal

import "testing"

// newEnv 由有序的 key/value 配對建立 EnvFile，方便測試使用。
func newEnv(pairs ...[2]string) *EnvFile {
	env := &EnvFile{Values: make(map[string]string)}
	for _, p := range pairs {
		if !env.Has(p[0]) {
			env.Order = append(env.Order, p[0])
		}
		env.Values[p[0]] = p[1]
	}
	return env
}

func TestCheck(t *testing.T) {
	example := newEnv(
		[2]string{"DB_HOST", "localhost"},
		[2]string{"DB_PORT", "5432"},
		[2]string{"API_KEY", ""},
	)
	env := newEnv(
		[2]string{"DB_HOST", "localhost"}, // ok
		[2]string{"DB_PORT", ""},          // empty
		// API_KEY 缺少                    // missing
		[2]string{"EXTRA", "x"},           // strict 模式下為 extra
	)

	t.Run("非 strict", func(t *testing.T) {
		issues := Check(example, env, false)
		want := []Issue{
			{Key: "DB_HOST", Severity: SeverityOK},
			{Key: "DB_PORT", Severity: SeverityEmpty},
			{Key: "API_KEY", Severity: SeverityMissing},
		}
		assertIssues(t, issues, want)
		if !HasMissing(issues) {
			t.Error("HasMissing = false, 預期 true")
		}
	})

	t.Run("strict 模式列出 extra", func(t *testing.T) {
		issues := Check(example, env, true)
		want := []Issue{
			{Key: "DB_HOST", Severity: SeverityOK},
			{Key: "DB_PORT", Severity: SeverityEmpty},
			{Key: "API_KEY", Severity: SeverityMissing},
			{Key: "EXTRA", Severity: SeverityExtra},
		}
		assertIssues(t, issues, want)
	})
}

func TestCheckNoMissing(t *testing.T) {
	example := newEnv([2]string{"A", "1"})
	env := newEnv([2]string{"A", "value"})

	issues := Check(example, env, false)
	if HasMissing(issues) {
		t.Error("HasMissing = true, 預期 false")
	}
}

// assertIssues 比對 issue 切片是否與預期完全相符（含順序）。
func assertIssues(t *testing.T, got, want []Issue) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("issue 數量 = %d, 預期 %d (%+v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("issue[%d] = %+v, 預期 %+v", i, got[i], want[i])
		}
	}
}
