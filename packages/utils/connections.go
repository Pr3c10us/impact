package utils

import (
	"context"
	"log"

	"github.com/Pr3c10us/impact/packages/configs"
	"google.golang.org/genai"
)

func NewGoogleGenAIClient(env *configs.EnvironmentVariables) *genai.Client {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey: env.Gemini.APIKEY,
	})
	if err != nil {
		log.Fatalf("failed to create Google GenAI client: %v", err)
	}
	return client
}
