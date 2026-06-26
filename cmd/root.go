package cmd

import (
	"fmt"
	"os"

	"github.com/JonaWu05/envcheck/internal"
	"github.com/spf13/cobra"
)

type options struct {
	example string
	env     string
	json    bool
	strict  bool
}

// NewRootCmd 建立 envcheck 的根 cobra 指令。
func NewRootCmd() *cobra.Command {
	opts := &options{}

	cmd := &cobra.Command{
		Use:   "envcheck",
		Short: "比對 .env 與 .env.example，找出缺少或空值的環境變數",
		Long: "envcheck 會將 .env 檔與 .env.example 範本比對，回報缺少或值為空的環境變數。\n\n" +
			"當有任何變數缺少時 exit code 為 1，否則為 0（方便 CI 使用）。",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd, opts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.example, "example", ".env.example", "範本檔路徑")
	flags.StringVar(&opts.env, "env", ".env", "實際 env 檔路徑")
	flags.BoolVar(&opts.json, "json", false, "以 JSON 格式輸出結果")
	flags.BoolVar(&opts.strict, "strict", false, "把 .env 有但 example 沒有的 extra key 也列為警告")

	return cmd
}

func run(cmd *cobra.Command, opts *options) error {
	example, err := internal.Parse(opts.example)
	if err != nil {
		return err
	}

	env, err := internal.Parse(opts.env)
	if err != nil {
		return err
	}

	issues := internal.Check(example, env, opts.strict)

	if opts.json {
		if err := internal.ReportJSON(cmd.OutOrStdout(), issues); err != nil {
			return err
		}
	} else {
		internal.ReportText(cmd.OutOrStdout(), issues)
	}

	if internal.HasMissing(issues) {
		// 不印出 usage/錯誤訊息，直接以非零狀態通知 CI 失敗。
		os.Exit(1)
	}

	return nil
}

// Execute 執行根指令，發生錯誤時以非零狀態結束。
func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "envcheck:", err)
		os.Exit(1)
	}
}
