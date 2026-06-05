package message

import (
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/llm/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessage_Content(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			TextContent{Text: "hello world"},
		},
	}

	content := m.Content()
	assert.Equal(t, "hello world", content.Text)
}

func TestMessage_ContentEmpty(t *testing.T) {
	m := &Message{Role: Assistant, Parts: []ContentPart{}}
	content := m.Content()
	assert.Equal(t, "", content.Text)
}

func TestMessage_ReasoningContent(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			ReasoningContent{Thinking: "let me think..."},
			TextContent{Text: "answer"},
		},
	}

	reasoning := m.ReasoningContent()
	assert.Equal(t, "let me think...", reasoning.Thinking)
}

func TestMessage_IsThinking(t *testing.T) {
	tests := []struct {
		name     string
		parts    []ContentPart
		expected bool
	}{
		{
			name:     "thinking with reasoning and no text",
			parts:    []ContentPart{ReasoningContent{Thinking: "hmm"}},
			expected: true,
		},
		{
			name:     "thinking with reasoning and text",
			parts:    []ContentPart{ReasoningContent{Thinking: "hmm"}, TextContent{Text: "answer"}},
			expected: false,
		},
		{
			name:     "thinking with reasoning and finished",
			parts:    []ContentPart{ReasoningContent{Thinking: "hmm"}, Finish{Reason: FinishReasonEndTurn}},
			expected: false,
		},
		{
			name:     "not thinking - no reasoning",
			parts:    []ContentPart{TextContent{Text: "answer"}},
			expected: false,
		},
		{
			name:     "not thinking - empty",
			parts:    []ContentPart{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Message{Role: Assistant, Parts: tt.parts}
			assert.Equal(t, tt.expected, m.IsThinking())
		})
	}
}

func TestMessage_AppendContent(t *testing.T) {
	m := &Message{Role: Assistant, Parts: []ContentPart{}}

	m.AppendContent("hello")
	assert.Equal(t, "hello", m.Content().Text)

	m.AppendContent(" world")
	assert.Equal(t, "hello world", m.Content().Text)
}

func TestMessage_AppendReasoningContent(t *testing.T) {
	m := &Message{Role: Assistant, Parts: []ContentPart{}}

	m.AppendReasoningContent("step 1")
	assert.Equal(t, "step 1", m.ReasoningContent().Thinking)

	m.AppendReasoningContent(", step 2")
	assert.Equal(t, "step 1, step 2", m.ReasoningContent().Thinking)
}

func TestMessage_ToolCalls(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			ToolCall{ID: "tc1", Name: "bash", Input: `{"command":"ls"}`},
			ToolCall{ID: "tc2", Name: "view", Input: `{"file_path":"main.go"}`},
		},
	}

	calls := m.ToolCalls()
	assert.Len(t, calls, 2)
	assert.Equal(t, "tc1", calls[0].ID)
	assert.Equal(t, "bash", calls[0].Name)
	assert.Equal(t, "tc2", calls[1].ID)
}

func TestMessage_ToolResults(t *testing.T) {
	m := &Message{
		Role: Tool,
		Parts: []ContentPart{
			ToolResult{ToolCallID: "tc1", Content: "file1.go\nfile2.go"},
		},
	}

	results := m.ToolResults()
	assert.Len(t, results, 1)
	assert.Equal(t, "tc1", results[0].ToolCallID)
	assert.Equal(t, "file1.go\nfile2.go", results[0].Content)
}

func TestMessage_SetToolCalls(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			ToolCall{ID: "old", Name: "old_tool"},
			TextContent{Text: "some text"},
		},
	}

	m.SetToolCalls([]ToolCall{
		{ID: "new1", Name: "bash"},
		{ID: "new2", Name: "view"},
	})

	calls := m.ToolCalls()
	assert.Len(t, calls, 2)
	assert.Equal(t, "new1", calls[0].ID)
	assert.Equal(t, "new2", calls[1].ID)

	// Text content should still be there
	assert.Equal(t, "some text", m.Content().Text)
}

func TestMessage_AddFinish(t *testing.T) {
	m := &Message{Role: Assistant, Parts: []ContentPart{}}

	m.AddFinish(FinishReasonEndTurn)
	assert.True(t, m.IsFinished())
	assert.Equal(t, FinishReasonEndTurn, m.FinishReason())

	// Adding another finish should replace the first
	m.AddFinish(FinishReasonMaxTokens)
	finishParts := 0
	for _, p := range m.Parts {
		if _, ok := p.(Finish); ok {
			finishParts++
		}
	}
	assert.Equal(t, 1, finishParts)
	assert.Equal(t, FinishReasonMaxTokens, m.FinishReason())
}

func TestMessage_FinishToolCall(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			ToolCall{ID: "tc1", Name: "bash", Input: "ls", Finished: false},
		},
	}

	m.FinishToolCall("tc1")
	calls := m.ToolCalls()
	assert.Len(t, calls, 1)
	assert.True(t, calls[0].Finished)
}

func TestMessage_AppendToolCallInput(t *testing.T) {
	m := &Message{
		Role: Assistant,
		Parts: []ContentPart{
			ToolCall{ID: "tc1", Name: "bash", Input: `{"com`, Finished: false},
		},
	}

	m.AppendToolCallInput("tc1", `mand":"ls"}`)
	calls := m.ToolCalls()
	assert.Equal(t, `{"command":"ls"}`, calls[0].Input)
}

func TestMessage_AddToolResult(t *testing.T) {
	m := &Message{Role: Tool, Parts: []ContentPart{}}
	m.AddToolResult(ToolResult{ToolCallID: "tc1", Content: "output"})
	assert.Len(t, m.ToolResults(), 1)
}

func TestMessage_AddImageURL(t *testing.T) {
	m := &Message{Role: User, Parts: []ContentPart{}}
	m.AddImageURL("https://example.com/img.png", "high")
	images := m.ImageURLContent()
	assert.Len(t, images, 1)
	assert.Equal(t, "https://example.com/img.png", images[0].URL)
	assert.Equal(t, "high", images[0].Detail)
}

func TestMessage_AddBinary(t *testing.T) {
	m := &Message{Role: User, Parts: []ContentPart{}}
	m.AddBinary("image/png", []byte{0x89, 0x50, 0x4E})
	binaries := m.BinaryContent()
	assert.Len(t, binaries, 1)
	assert.Equal(t, "image/png", binaries[0].MIMEType)
}

func TestBinaryContent_String_OpenAI(t *testing.T) {
	bc := BinaryContent{
		MIMEType: "image/png",
		Data:     []byte("test"),
	}
	result := bc.String(models.ProviderOpenAI)
	assert.Contains(t, result, "data:image/png;base64,")
}

func TestBinaryContent_String_Anthropic(t *testing.T) {
	bc := BinaryContent{
		MIMEType: "image/png",
		Data:     []byte("test"),
	}
	result := bc.String(models.ProviderAnthropic)
	assert.NotContains(t, result, "data:")
	assert.Contains(t, result, "dGVzdA==")
}

func TestMessage_ImageURLContent_Multiple(t *testing.T) {
	m := &Message{
		Role: User,
		Parts: []ContentPart{
			ImageURLContent{URL: "https://a.com/1.png"},
			ImageURLContent{URL: "https://b.com/2.png"},
		},
	}
	images := m.ImageURLContent()
	assert.Len(t, images, 2)
}

func TestFinishReason_Constants(t *testing.T) {
	assert.Equal(t, FinishReason("end_turn"), FinishReasonEndTurn)
	assert.Equal(t, FinishReason("max_tokens"), FinishReasonMaxTokens)
	assert.Equal(t, FinishReason("tool_use"), FinishReasonToolUse)
	assert.Equal(t, FinishReason("canceled"), FinishReasonCanceled)
	assert.Equal(t, FinishReason("error"), FinishReasonError)
	assert.Equal(t, FinishReason("permission_denied"), FinishReasonPermissionDenied)
}

func TestMessageRole_Constants(t *testing.T) {
	assert.Equal(t, MessageRole("assistant"), Assistant)
	assert.Equal(t, MessageRole("user"), User)
	assert.Equal(t, MessageRole("system"), System)
	assert.Equal(t, MessageRole("tool"), Tool)
}

func TestContentPart_ImplementsInterface(t *testing.T) {
	// Verify all content types implement ContentPart
	var _ ContentPart = TextContent{}
	var _ ContentPart = ReasoningContent{}
	var _ ContentPart = ImageURLContent{}
	var _ ContentPart = BinaryContent{}
	var _ ContentPart = ToolCall{}
	var _ ContentPart = ToolResult{}
	var _ ContentPart = Finish{}
}

func TestDiffError_Error(t *testing.T) {
	// Import-free: just verify the content.go compiles with the models package
	require.NotPanics(t, func() {
		_ = TextContent{Text: "test"}.String()
		_ = ReasoningContent{Thinking: "hmm"}.String()
		_ = ImageURLContent{URL: "http://example.com"}.String()
	})
}
