package internal

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTemp 在測試暫存目錄寫入內容並回傳檔案路徑。
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("寫入暫存檔失敗: %v", err)
	}
	return path
}

func TestParse(t *testing.T) {
	content := "" +
		"# 這是註解\n" +
		"\n" +
		"   \n" +
		"DB_HOST=localhost\n" +
		"DB_PORT = 5432 \n" +
		"EMPTY=\n" +
		"WITH_COMMENT=value # 行內註解\n" +
		"QUOTED=\"a#b\"\n" +
		"SINGLE='c#d'\n" +
		"NO_EQUALS_LINE\n" +
		"=no_key\n" +
		"DB_HOST=overwritten\n"

	env, err := Parse(writeTemp(t, content))
	if err != nil {
		t.Fatalf("Parse 回傳錯誤: %v", err)
	}

	want := map[string]string{
		"DB_HOST":      "overwritten", // 後者覆蓋前者
		"DB_PORT":      "5432",        // key 與 value 兩側空白皆去除
		"EMPTY":        "",            // 空值
		"WITH_COMMENT": "value",       // 行內註解被移除
		"QUOTED":       "\"a#b\"",     // 雙引號內的 # 保留
		"SINGLE":       "'c#d'",       // 單引號內的 # 保留
	}

	if len(env.Values) != len(want) {
		t.Fatalf("key 數量 = %d, 預期 %d (%v)", len(env.Values), len(want), env.Values)
	}
	for k, v := range want {
		got, ok := env.Values[k]
		if !ok {
			t.Errorf("缺少 key %q", k)
			continue
		}
		if got != v {
			t.Errorf("key %q = %q, 預期 %q", k, got, v)
		}
	}
}

func TestParseOrderPreservedAndDeduped(t *testing.T) {
	content := "A=1\nB=2\nA=3\nC=4\n"
	env, err := Parse(writeTemp(t, content))
	if err != nil {
		t.Fatalf("Parse 回傳錯誤: %v", err)
	}

	want := []string{"A", "B", "C"}
	if len(env.Order) != len(want) {
		t.Fatalf("Order = %v, 預期 %v", env.Order, want)
	}
	for i, k := range want {
		if env.Order[i] != k {
			t.Errorf("Order[%d] = %q, 預期 %q", i, env.Order[i], k)
		}
	}
}

func TestParseMissingFile(t *testing.T) {
	_, err := Parse(filepath.Join(t.TempDir(), "does-not-exist"))
	if err == nil {
		t.Fatal("預期讀取不存在的檔案會回傳錯誤，但 err 為 nil")
	}
}
