package adapters

import (
	ai2 "github.com/Pr3c10us/impact/internals/adapters/ai"
	"github.com/Pr3c10us/impact/internals/domains/ai"
	"google.golang.org/genai"

	"github.com/Pr3c10us/impact/packages/configs"
)

type AdapterDependencies struct {
	EnvironmentVariables *configs.EnvironmentVariables
	GoogleGenAIClient    *genai.Client
}

type Adapters struct {
	Dependencies         AdapterDependencies
	EnvironmentVariables *configs.EnvironmentVariables
	AiImplementation     ai.Interface
}

func NewAdapters(dependencies AdapterDependencies) *Adapters {
	return &Adapters{
		Dependencies:         dependencies,
		EnvironmentVariables: dependencies.EnvironmentVariables,
		AiImplementation:     ai2.NewGoogleAI(dependencies.GoogleGenAIClient, dependencies.EnvironmentVariables.Gemini),
	}
}
