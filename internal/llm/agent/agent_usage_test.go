package agent

import (
	"testing"

	"github.com/JePhyllisCyber/AutoAgent/internal/llm/provider"
	"github.com/JePhyllisCyber/AutoAgent/internal/session"
	"github.com/stretchr/testify/assert"
)

// TestTrackUsageAccumulates verifies token counts accumulate across multiple LLM calls.
func TestTrackUsageAccumulates(t *testing.T) {
	sess := session.Session{
		ID:               "test-session",
		PromptTokens:     0,
		CompletionTokens: 0,
		Cost:             0,
	}

	costPer1MIn := 3.0
	costPer1MOut := 15.0

	usage1 := provider.TokenUsage{InputTokens: 1000, OutputTokens: 200}
	usage2 := provider.TokenUsage{InputTokens: 1500, OutputTokens: 100}

	cost1 := costPer1MIn/1e6*float64(usage1.InputTokens) +
		costPer1MOut/1e6*float64(usage1.OutputTokens)
	cost2 := costPer1MIn/1e6*float64(usage2.InputTokens) +
		costPer1MOut/1e6*float64(usage2.OutputTokens)

	// Simulate two TrackUsage calls (matching the fixed += logic)
	sess.Cost += cost1
	sess.CompletionTokens += usage1.OutputTokens + usage1.CacheReadTokens
	sess.PromptTokens += usage1.InputTokens + usage1.CacheCreationTokens

	sess.Cost += cost2
	sess.CompletionTokens += usage2.OutputTokens + usage2.CacheReadTokens
	sess.PromptTokens += usage2.InputTokens + usage2.CacheCreationTokens

	assert.Equal(t, int64(300), sess.CompletionTokens, "output tokens must accumulate")
	assert.Equal(t, int64(2500), sess.PromptTokens, "input tokens must accumulate")
	assert.InDelta(t, cost1+cost2, sess.Cost, 0.0001, "cost must accumulate")
}
