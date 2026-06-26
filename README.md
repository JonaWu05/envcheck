![CI](https://github.com/JonaWu05/envcheck/actions/workflows/ci.yml/badge.svg)
# envcheck

比對 `.env.example` 與 `.env`，找出**缺少**或**空值**的環境變數。專為 CI 設計——有缺漏時 exit code 為 1，方便擋下不完整的設定。

## 安裝

```bash
go install github.com/JonaWu05/envcheck@latest
```

或自行編譯：

```bash
git clone https://github.com/JonaWu05/envcheck.git
cd envcheck
go build -o envcheck .
```

## 使用

```bash
# 使用預設路徑（.env.example 與 .env）
envcheck

# 指定路徑
envcheck --example config/.env.example --env config/.env

# 以 JSON 輸出（方便程式處理）
envcheck --json

# strict 模式：.env 有但 example 沒有的 key 也列為警告
envcheck --strict
```

### Flags

| Flag | 預設值 | 說明 |
|------|--------|------|
| `--example` | `.env.example` | 範本檔路徑 |
| `--env` | `.env` | 實際 env 檔路徑 |
| `--json` | `false` | 以 JSON 格式輸出結果 |
| `--strict` | `false` | 把 `.env` 有但 example 沒有的 extra key 也列為警告 |

## 比對結果

每個 key 會被分類為下列其中一種：

| 嚴重度 | 意義 | 終端顯示 |
|--------|------|----------|
| `missing` | example 有此 key，但 `.env` 完全沒有 | 紅色 ✗ |
| `empty` | `.env` 有此 key，但值為空字串 | 黃色 ⚠ |
| `extra` | （`--strict`）`.env` 有但 example 沒有 | 青色 ⚠ |
| `ok` | `.env` 有此 key 且值非空 | 綠色 ✓ |

### 終端輸出範例

```
✓ DB_HOST ok
⚠ DB_PORT empty
✗ API_KEY missing

1 ok, 1 missing, 1 empty, 0 extra
```

### JSON 輸出範例

```json
[
  { "key": "DB_HOST", "severity": "ok" },
  { "key": "DB_PORT", "severity": "empty" },
  { "key": "API_KEY", "severity": "missing" }
]
```

## Exit code

| Code | 條件 |
|------|------|
| `0` | 沒有任何 missing 的變數 |
| `1` | 存在至少一個 missing 的變數 |

> 注意：`empty` 與 `extra` 只會顯示為警告，**不會**讓 exit code 變成非零，只有 `missing` 會。

## 解析規則

- 略過空白行與以 `#` 開頭的註解行
- 格式為 `key=value`，value 可為空
- 未被引號包住的行內 `#` 之後視為註解並捨棄（引號內的 `#` 會保留）
- key 與 value 兩側空白會自動去除
- 同一 key 重複出現時，以最後一筆為準

## 在 CI 使用

GitHub Actions 範例：

```yaml
- name: 檢查環境變數設定
  run: |
    go install github.com/JonaWu05/envcheck@latest
    envcheck --example .env.example --env .env
```

任何變數 missing 時這個步驟會失敗，擋下不完整的部署。

## 開發

```bash
go test ./...   # 執行測試
go vet ./...    # 靜態檢查
go build .      # 編譯
```

## 授權

[MIT](LICENSE)
