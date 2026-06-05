package models

const (
	ProviderGLM ModelProvider = "glm"

	GLM51       ModelID = "glm-5.1"
	GLM4Flash   ModelID = "glm-4-flash"
	GLM4Plus    ModelID = "glm-4-plus"
	GLM4Long    ModelID = "glm-4-long"
)

var GLMModels = map[ModelID]Model{
	GLM51: {
		ID:               GLM51,
		Name:             "GLM-5.1",
		Provider:         ProviderGLM,
		APIModel:         "glm-5.1",
		CostPer1MIn:      0.5,
		CostPer1MOut:     0.5,
		ContextWindow:    128_000,
		DefaultMaxTokens: 16_384,
	},
	GLM4Flash: {
		ID:               GLM4Flash,
		Name:             "GLM-4 Flash",
		Provider:         ProviderGLM,
		APIModel:         "glm-4-flash",
		CostPer1MIn:      0.1,
		CostPer1MOut:     0.1,
		ContextWindow:    128_000,
		DefaultMaxTokens: 4_096,
	},
	GLM4Plus: {
		ID:               GLM4Plus,
		Name:             "GLM-4 Plus",
		Provider:         ProviderGLM,
		APIModel:         "glm-4-plus",
		CostPer1MIn:      0.05,
		CostPer1MOut:     0.05,
		ContextWindow:    128_000,
		DefaultMaxTokens: 4_096,
	},
	GLM4Long: {
		ID:               GLM4Long,
		Name:             "GLM-4 Long",
		Provider:         ProviderGLM,
		APIModel:         "glm-4-long",
		CostPer1MIn:      0.1,
		CostPer1MOut:     0.1,
		ContextWindow:    1_000_000,
		DefaultMaxTokens: 4_096,
	},
}
