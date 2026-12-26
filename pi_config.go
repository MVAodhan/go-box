package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	// piAgentDir is the Pi agent directory inside the sandbox. The Sprites base
	// image runs as the `sprite` user, so this is that user's agent directory.
	piAgentDir = "/home/sprite/.pi/agent"

	// piProviderName is the custom provider name Pi uses to reach OpenRouter
	// through the Sprites connector gateway.
	piProviderName = "sprites-openrouter"

	// piDefaultModel is the model Pi selects by default.
	piDefaultModel = "qwen/qwen4-35b-a3b"

	// piConfigSettingKey is the app_settings key for persisted Pi overrides.
	piConfigSettingKey = "pi_config"
)

// piModels are the default OpenRouter model IDs made available to Pi.
var piModels = []string{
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

// defaultPiConfig returns the built-in Pi provider and models configuration.
func defaultPiConfig() PiConfigView {
	models := make([]string, len(piModels))
	copy(models, piModels)
	return PiConfigView{
		DefaultProvider: piProviderName,
		DefaultModel:    piDefaultModel,
		Providers: []PiProviderView{
			{
				Name:    piProviderName,
				BaseURL: "", // auto-resolved from the org's OpenRouter connector gateway
				API:     "openai-completions",
				APIKey:  "sprites-gateway",
				Models:  models,
			},
		},
	}
}

// normalizePiConfig trims inputs, drops blank model lines, and validates the
// config before saving or injecting it into a sandbox.
func normalizePiConfig(cfg PiConfigView) (PiConfigView, error) {
	if len(cfg.Providers) == 0 {
		return PiConfigView{}, fmt.Errorf("at least one provider is required")
	}

	seen := make(map[string]bool, len(cfg.Providers))
	out := PiConfigView{
		DefaultProvider: strings.TrimSpace(cfg.DefaultProvider),
		DefaultModel:    strings.TrimSpace(cfg.DefaultModel),
		Providers:       make([]PiProviderView, 0, len(cfg.Providers)),
	}

	for _, p := range cfg.Providers {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return PiConfigView{}, fmt.Errorf("every provider needs a name")
		}
		if seen[name] {
			return PiConfigView{}, fmt.Errorf("duplicate provider name %q", name)
		}
		seen[name] = true

		baseURL := strings.TrimSpace(p.BaseURL)
		if name != piProviderName && baseURL == "" {
			return PiConfigView{}, fmt.Errorf("provider %q needs a base URL", name)
		}

		api := strings.TrimSpace(p.API)
		if api == "" {
			api = "openai-completions"
		}
		apiKey := strings.TrimSpace(p.APIKey)
		if apiKey == "" {
			apiKey = "sprites-gateway"
		}

		var models []string
		for _, m := range p.Models {
			m = strings.TrimSpace(m)
			if m != "" {
				models = append(models, m)
			}
		}
		if len(models) == 0 {
			return PiConfigView{}, fmt.Errorf("provider %q needs at least one model", name)
		}

		out.Providers = append(out.Providers, PiProviderView{
			Name:    name,
			BaseURL: baseURL,
			API:     api,
			APIKey:  apiKey,
			Models:  models,
		})
	}

	// Ensure defaultProvider/defaultModel point to a valid entry.
	var defaultProv *PiProviderView
	for i := range out.Providers {
		if out.Providers[i].Name == out.DefaultProvider {
			defaultProv = &out.Providers[i]
			break
		}
	}
	if defaultProv == nil {
		defaultProv = &out.Providers[0]
		out.DefaultProvider = defaultProv.Name
	}
	modelValid := false
	for _, m := range defaultProv.Models {
		if m == out.DefaultModel {
			modelValid = true
			break
		}
	}
	if !modelValid {
		out.DefaultModel = defaultProv.Models[0]
	}

	return out, nil
}

// piConfigFilesFor encodes models.json and settings.json for cfg. If any
// provider is `sprites-openrouter` with an empty BaseURL, openRouterBaseURL is
// substituted.
func piConfigFilesFor(cfg PiConfigView, openRouterBaseURL string) (modelsJSON, settingsJSON []byte, err error) {
	providers := make(map[string]piProviderConfig, len(cfg.Providers))
	for _, p := range cfg.Providers {
		baseURL := p.BaseURL
		if p.Name == piProviderName && baseURL == "" {
			baseURL = openRouterBaseURL
		}
		modelList := make([]piModelEntry, 0, len(p.Models))
		for _, id := range p.Models {
			modelList = append(modelList, piModelEntry{ID: id})
		}
		providers[p.Name] = piProviderConfig{
			BaseURL: baseURL,
			API:     p.API,
			APIKey:  p.APIKey,
			Models:  modelList,
		}
	}

	modelsJSON, err = json.MarshalIndent(piModelsConfig{
		Providers: providers,
	}, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("pi: encoding models.json: %w", err)
	}
	settingsJSON, err = json.MarshalIndent(piSettingsConfig{
		DefaultProvider: cfg.DefaultProvider,
		DefaultModel:    cfg.DefaultModel,
	}, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("pi: encoding settings.json: %w", err)
	}
	return modelsJSON, settingsJSON, nil
}

func (s *SandboxService) loadPiConfig(ctx context.Context) (PiConfigView, error) {
	raw, ok, err := s.st.GetSetting(ctx, piConfigSettingKey)
	if err != nil {
		return PiConfigView{}, err
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultPiConfig(), nil
	}
	var cfg PiConfigView
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return defaultPiConfig(), nil
	}
	normalized, err := normalizePiConfig(cfg)
	if err != nil {
		return defaultPiConfig(), nil
	}
	return normalized, nil
}

// GetPiConfig returns the active Pi providers and models configuration (saved
// override if set, otherwise the built-in defaults).
func (s *SandboxService) GetPiConfig() (PiConfigView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return s.loadPiConfig(ctx)
}

// SavePiConfig validates and persists the Pi providers/models override. New
// sandboxes pick it up automatically; existing sandboxes can be updated via
// ApplyPiConfig.
func (s *SandboxService) SavePiConfig(cfg PiConfigView) error {
	normalized, err := normalizePiConfig(cfg)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return fmt.Errorf("pi: encoding config: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return s.st.SetSetting(ctx, piConfigSettingKey, string(raw))
}

// ResetPiConfig clears any saved Pi override and returns the built-in defaults.
func (s *SandboxService) ResetPiConfig() (PiConfigView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := s.st.DeleteSetting(ctx, piConfigSettingKey); err != nil {
		return PiConfigView{}, err
	}
	return defaultPiConfig(), nil
}

// ApplyPiConfig writes the currently saved Pi models.json and settings.json
// into an existing sandbox.
func (s *SandboxService) ApplyPiConfig(id string) error {
	if err := validateSpriteName(id); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	return s.configurePi(ctx, id)
}

// configurePi writes Pi's models.json and settings.json into the sandbox using
// the saved Pi configuration (or built-in defaults).
func (s *SandboxService) configurePi(ctx context.Context, name string) error {
	cfg, err := s.loadPiConfig(ctx)
	if err != nil {
		return err
	}

	var openRouterBaseURL string
	for _, p := range cfg.Providers {
		if p.Name == piProviderName && p.BaseURL == "" {
			openRouterBaseURL, err = s.client.OpenRouterGatewayBaseURL(ctx)
			if err != nil {
				return err
			}
			break
		}
	}

	modelsJSON, settingsJSON, err := piConfigFilesFor(cfg, openRouterBaseURL)
	if err != nil {
		return err
	}
	if err := s.client.WriteFile(ctx, name, piAgentDir+"/models.json", modelsJSON); err != nil {
		return err
	}
	return s.client.WriteFile(ctx, name, piAgentDir+"/settings.json", settingsJSON)
}
