package internal

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// EnvFile 儲存 env 檔解析後的 key/value，並以 Order 記錄 key 首次出現的順序，
// 讓輸出結果保持穩定一致。
type EnvFile struct {
	Values map[string]string
	Order  []string
}

// Has 回報該 key 是否存在於檔案中。
func (e *EnvFile) Has(key string) bool {
	_, ok := e.Values[key]
	return ok
}

// Parse 讀取 env 格式檔案並回傳解析後的 key/value。
//
// 解析規則：
//   - 略過空白行與以 '#' 開頭的註解行
//   - 每一筆格式為 "key=value"，value 可為空
//   - 未被引號包住的 '#' 之後視為行內註解，整段捨棄
func Parse(path string) (*EnvFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	env := &EnvFile{Values: make(map[string]string)}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		key, value, ok := parseLine(scanner.Text())
		if !ok {
			continue
		}
		if !env.Has(key) {
			env.Order = append(env.Order, key)
		}
		env.Values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return env, nil
}

// parseLine 從單行中取出 key/value。當該行為空白、註解或非有效項目時，
// 第三個回傳值為 false。
func parseLine(line string) (key, value string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", false
	}

	eq := strings.IndexByte(trimmed, '=')
	if eq < 0 {
		return "", "", false
	}

	key = strings.TrimSpace(trimmed[:eq])
	if key == "" {
		return "", "", false
	}

	value = stripInlineComment(trimmed[eq+1:])
	value = strings.TrimSpace(value)
	return key, value, true
}

// stripInlineComment 移除 value 中的行內 '#' 註解，同時尊重單引號與雙引號，
// 使引號內的 '#' 得以保留。
func stripInlineComment(value string) string {
	var quote byte
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '#':
			return value[:i]
		}
	}
	return value
}
