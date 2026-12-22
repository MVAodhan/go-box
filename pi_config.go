package main

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	// piAgentDir is the Pi agent directory inside the sandbox. The Sprites base
	// image runs as the `sprite` user, so this is that user's agent directory.
	piAgentDir = "/home/sprite/.pi/agent"

	// piProviderName is the custom provider name Pi uses to reach OpenRouter
	// through the Sprites connector gateway.
	piProviderName = "sprites-openrouter"

	// piDefaultModel is the model Pi selects by default.
	piDefaultModel = "openai/gpt-4o-mini"
)

// piModels are the OpenRouter model IDs made available to Pi.
var piModels = []string{
	"openai/gpt-4o-mini",
	"qwen/qwen4-35b-a3b",
	"minimax/minimax-m4",
}

// piModelsConfig is the top-level models.json shape.
type piModelsConfig struct {
	Providers map[string]piProviderConfig `json:"providers"`
}

// piProviderConfig is one provider entry in models.json.
type piProviderConfig struct {
	BaseURL string         `json:"baseUrl"`
	API     string         `json:"api"`
	APIKey  string         `json:"apiKey"`
	Models  []piModelEntry `json:"models"`
}

// piModelEntry is one model in a provider's models list.
type piModelEntry struct {
	ID string `json:"id"`
}

// piSettingsConfig is the settings.json shape that pins the startup model.
type piSettingsConfig struct {
	DefaultProvider string `json:"defaultProvider"`
	DefaultModel    string `json:"defaultModel"`
}

// piConfigFiles returns the models.json and settings.json contents that point
// Pi at the OpenRouter connector gateway at baseURL. The apiKey is a
// placeholder: the gateway authenticates by Sprite identity and injects the
// stored credential, so Pi never holds a real key.
func piConfigFiles(baseURL string) (modelsJSON, settingsJSON []byte, err error) {
	modelList := make([]piModelEntry, 0, len(piModels))
	for _, id := range piModels {
		modelList = append(modelList, piModelEntry{ID: id})
	}
	modelsJSON, err = json.MarshalIndent(piModelsConfig{
		Providers: map[string]piProviderConfig{
			piProviderName: {
				BaseURL: baseURL,
				API:     "openai-completions",
				APIKey:  "sprites-gateway",
				Models:  modelList,
			},
		},
	}, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("pi: encoding models.json: %w", err)
	}
	settingsJSON, err = json.MarshalIndent(piSettingsConfig{
		DefaultProvider: piProviderName,
		DefaultModel:    piDefaultModel,
	}, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("pi: encoding settings.json: %w", err)
	}
	return modelsJSON, settingsJSON, nil
}

// configurePi writes Pi's models.json and settings.json into the sandbox so Pi
// uses OpenRouter through the organization's connector gateway.
func (s *SandboxService) configurePi(ctx context.Context, name string) error {
	baseURL, err := s.client.OpenRouterGatewayBaseURL(ctx)
	if err != nil {
		return err
	}
	modelsJSON, settingsJSON, err := piConfigFiles(baseURL)
	if err != nil {
		return err
	}
	if err := s.client.WriteFile(ctx, name, piAgentDir+"/models.json", modelsJSON); err != nil {
		return err
	}
	return s.client.WriteFile(ctx, name, piAgentDir+"/settings.json", settingsJSON)
}
