package format

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_ValidFormats(t *testing.T) {
	tests := []struct {
		input    string
		expected OutputFormat
	}{
		{"text", Text},
		{"TEXT", Text},
		{"Text", Text},
		{"json", JSON},
		{"JSON", JSON},
		{"  text  ", Text},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := Parse(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParse_InvalidFormat(t *testing.T) {
	_, err := Parse("xml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid format")
}

func TestIsValid(t *testing.T) {
	assert.True(t, IsValid("text"))
	assert.True(t, IsValid("json"))
	assert.True(t, IsValid("JSON"))
	assert.False(t, IsValid("xml"))
	assert.False(t, IsValid(""))
}

func TestFormatOutput_Text(t *testing.T) {
	result := FormatOutput("hello world", "text")
	assert.Equal(t, "hello world", result)
}

func TestFormatOutput_JSON(t *testing.T) {
	result := FormatOutput("hello world", "json")
	assert.Contains(t, result, `"response"`)
	assert.Contains(t, result, "hello world")

	// Verify it's valid JSON
	var parsed struct {
		Response string `json:"response"`
	}
	err := json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)
	assert.Equal(t, "hello world", parsed.Response)
}

func TestFormatOutput_JSONWithNewlines(t *testing.T) {
	result := FormatOutput("line1\nline2\nline3", "json")
	var parsed struct {
		Response string `json:"response"`
	}
	err := json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)
	assert.Contains(t, parsed.Response, "line1")
}

func TestFormatOutput_InvalidFormat(t *testing.T) {
	result := FormatOutput("hello", "xml")
	assert.Equal(t, "hello", result)
}

func TestFormatOutput_DefaultIsText(t *testing.T) {
	result := FormatOutput("content", "text")
	assert.Equal(t, "content", result)
}

func TestOutputFormat_String(t *testing.T) {
	assert.Equal(t, "text", string(Text))
	assert.Equal(t, "json", string(JSON))
}

func TestSupportedFormats(t *testing.T) {
	assert.Contains(t, SupportedFormats, "text")
	assert.Contains(t, SupportedFormats, "json")
	assert.Len(t, SupportedFormats, 2)
}

func TestGetHelpText(t *testing.T) {
	help := GetHelpText()
	assert.Contains(t, help, "text")
	assert.Contains(t, help, "json")
}

func TestFormatOutput_SpecialCharacters(t *testing.T) {
	result := FormatOutput(`hello "world" \t \n`, "json")
	var parsed struct {
		Response string `json:"response"`
	}
	err := json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)
	assert.Contains(t, parsed.Response, `hello "world"`)
}

func TestFormatOutput_EmptyContent(t *testing.T) {
	result := FormatOutput("", "json")
	var parsed struct {
		Response string `json:"response"`
	}
	err := json.Unmarshal([]byte(result), &parsed)
	require.NoError(t, err)
	assert.Equal(t, "", parsed.Response)
}

func TestFormatOutput_MultilineContent(t *testing.T) {
	content := "line1\nline2\nline3"
	result := FormatOutput(content, "json")
	assert.True(t, strings.Contains(result, "line1"))
	assert.True(t, json.Valid([]byte(result)))
}
