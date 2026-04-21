package tools

import (
	"context"

	"github.com/tsukiyoz/tiny-claw/internal/schema"
)

//go:generate mockgen -source=registry.go -destination=mocks/mock_registry.go -package=mocks
type Registry interface {
	GetAvaliableTools() []schema.Tool
	Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult
}
