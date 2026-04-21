package schema

import "encoding/json"

type Role string

const (
	RoleSystem    Role = "system"    // 系统提示词
	RoleUser      Role = "user"      // 用户输入 / 工具执行的结果
	RoleAssistant Role = "assistant" // 模型输出：包含推理或工具调用
)

type Message struct {
	Role       Role       `json:"role"`                   // 消息角色
	Content    string     `json:"content"`                // 消息内容
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // 工具调用列表（仅 assistant 角色）
	ToolCallID string     `json:"tool_call_id,omitempty"` // 工具调用 ID，表示content来自工具调用结果（仅 user 角色）
}

type ToolCall struct {
	ID   string          `json:"id"`   // 工具调用 ID
	Name string          `json:"name"` // 调用的工具名词（如bash）
	Args json.RawMessage `json:"args"`
}

type ToolResult struct {
	ToolCallID string `json:"tool_call_id"` // 对应的工具调用 ID
	Status     string `json:"status"`       // 调用状态，如 "success" 或 "error"
	Output     string `json:"result"`       // 工具调用结果
}

type Tool struct {
	Name        string      `json:"name"`         // 工具名称
	Description string      `json:"description"`  // 工具描述
	InputSchema interface{} `json:"input_schema"` // 输入参数的 JSON Schema
}
