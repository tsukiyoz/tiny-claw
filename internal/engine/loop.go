package engine

import (
	"context"
	"log/slog"

	"github.com/tsukiyoz/tiny-claw/internal/llm"
	"github.com/tsukiyoz/tiny-claw/internal/schema"
	"github.com/tsukiyoz/tiny-claw/internal/tools"
)

type Engine struct {
	LLM   llm.LLM
	Tools tools.Registry

	Workspace string
}

func NewEngine(llm llm.LLM, tools tools.Registry, workDir string) *Engine {
	return &Engine{
		LLM:       llm,
		Tools:     tools,
		Workspace: workDir,
	}
}

func (e *Engine) Run(ctx context.Context, prompt string) error {
	slog.Info("Engine running", "workspace", e.Workspace)

	contextHistory := []*schema.Message{
		{
			Role:    schema.RoleSystem,
			Content: "You are tiny-claw, an expert coding assistant. You have full access to tools in the workspace.",
		},
		{
			Role:    schema.RoleUser,
			Content: prompt,
		},
	}

	turnCount := 0

	for {
		turnCount++

		slog.Info("Engine turn executed", "turn", turnCount)

		availableTools := e.Tools.GetAvaliableTools()

		slog.Info("🤔 thinking (Reasoning)...")
		respMsg, err := e.LLM.Generate(ctx, contextHistory, availableTools)
		if err != nil {
			slog.Error("LLM failed to generate", "err", err)
			return err
		}

		contextHistory = append(contextHistory, respMsg)

		if respMsg.Content != "" {
			slog.Info("🤫 " + respMsg.Content)
		}

		if len(respMsg.ToolCalls) == 0 {
			slog.Info("No tool call, engine run completed")
			break
		}

		slog.Info("Engine executing tool calls", "tool_calls_count", len(respMsg.ToolCalls))

		for _, toolCall := range respMsg.ToolCalls {
			slog.Info("🤫 -> execute tool call", "name", toolCall.Name, "args", toolCall.Args)

			result := e.Tools.Execute(ctx, toolCall)

			switch result.Status {
			case "success":
				slog.Info("🤩  -> tool call success", "result_bytes", len(result.Output))
			case "error":
				slog.Error("😞  -> tool call failed", "output", result.Output)
			}

			observationMsg := &schema.Message{
				Role:       schema.RoleUser,
				Content:    result.Output,
				ToolCallID: toolCall.ID,
			}
			contextHistory = append(contextHistory, observationMsg)
		}
	}

	return nil
}
