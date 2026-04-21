/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/tsukiyoz/tiny-claw/internal/engine"
	llmmocks "github.com/tsukiyoz/tiny-claw/internal/llm/mocks"
	"github.com/tsukiyoz/tiny-claw/internal/schema"
	toolsmocks "github.com/tsukiyoz/tiny-claw/internal/tools/mocks"
	"go.uber.org/mock/gomock"
)

// clawCmd represents the claw command
var clawCmd = &cobra.Command{
	Use:   "claw",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		workspace, _ := os.Getwd()

		ctrl := gomock.NewController(nil)

		l := llmmocks.NewMockLLM(ctrl)
		llmCallCount := 0
		l.EXPECT().Generate(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, messages []*schema.Message, avaliableTools []schema.Tool) (*schema.Message, error) {
				llmCallCount++
				if llmCallCount == 1 {
					return &schema.Message{
						Role:    schema.RoleAssistant,
						Content: "让我来看看当前目录下有什么文件。",
						ToolCalls: []schema.ToolCall{
							{ID: "call_123", Name: "bash", Args: []byte(`{"command": "ls -la"}`)},
						},
					}, nil
				}
				return &schema.Message{
					Role:    schema.RoleAssistant,
					Content: "我看到了文件列表，里面包含main.go，任务完成！",
				}, nil
			},
		).AnyTimes()

		t := toolsmocks.NewMockRegistry(ctrl)

		t.EXPECT().GetAvaliableTools().Return([]schema.Tool{
			{Name: "bash", Description: "Execute a bash command"},
		}).AnyTimes()

		t.EXPECT().Execute(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, call schema.ToolCall) schema.ToolResult {
			return schema.ToolResult{ToolCallID: call.ID, Output: "-rw-r--r-- 1 user group 234 Oct 24 10:00 main.go\n", Status: "success"}
		}).AnyTimes()

		engine := engine.NewEngine(l, t, workspace)

		return engine.Run(cmd.Context(), "请帮我检查当前目录下的文件")
	},
}

func init() {
	rootCmd.AddCommand(clawCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// clawCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// clawCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
