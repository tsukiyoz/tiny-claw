package llm

import (
	"context"

	"github.com/tsukiyoz/tiny-claw/internal/schema"
)

//go:generate mockgen -source=llm.go -destination=mocks/mock_llm.go -package=mocks
type LLM interface {
	Generate(ctx context.Context, messages []*schema.Message, avaliableTools []schema.Tool) (*schema.Message, error)
}
