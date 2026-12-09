// ┌──────────────────────────────────────────────────────────────────────┐
// │  page_settings.go — AI & App Settings Page                         │
// │                                                                    │
// │  Non-secret settings (provider, model, host, temperature, tokens)  │
// │  are persisted to ~/.config/pingo/settings.json.                   │
// │  API keys are NEVER written to disk — use the ANTHROPIC_API_KEY    │
// │  environment variable or enter the key in the masked input         │
// │  (held in memory only for the current session).                    │
// └──────────────────────────────────────────────────────────────────────┘
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/amken3d/immygo/ai"
	"github.com/amken3d/immygo/ui"
)

// settingsFieldWidth is the width of the text fields on this page.
// Since ImmyGo v0.1.7, text fields default to a fixed 200dp
// (widget.DefaultTextFieldWidth) instead of growing to fit their
// placeholder, so we size them explicitly with Style(...).Width().
const settingsFieldWidth = 420

// Persistent settings widgets — must live at package level.
var (
	providerDropdown = ui.Dropdown("auto", "ollama", "anthropic", "yzma", "simulation").
				Placeholder("Provider").
				OnSelect(func(i int, s string) {
			aiProviderChoice.Set(s)
		})

	modelInput = ui.Input().Placeholder("Model name (e.g. qwen2.5-coder)")

	ollamaHostInput = ui.Input().Placeholder("Ollama host (default: http://localhost:11434)")

	apiKeyInput = ui.Password().Placeholder("API Key (session only, not saved to disk)")

	temperatureSlider = ui.Slider(0, 1, 0.7).OnChange(func(v float32) {
		aiTemperature.Set(v)
	})

	maxTokensInput = ui.Input().Placeholder("Max tokens (default: 256)")
)

// loadSettingsIntoUI populates the UI widgets from the persisted config.
func loadSettingsIntoUI() {
	cfg := loadConfig()

	aiProviderChoice.Set(cfg.Provider)
	aiTemperature.Set(cfg.Temperature)

	// Set dropdown to match saved provider
	providers := []string{"auto", "ollama", "anthropic", "yzma", "simulation"}
	for i, p := range providers {
		if p == cfg.Provider {
			providerDropdown.SetSelected(i)
			break
		}
	}

	if cfg.Model != "" {
		modelInput.SetValue(cfg.Model)
	}
	if cfg.OllamaHost != "" {
		ollamaHostInput.SetValue(cfg.OllamaHost)
	}
	if cfg.MaxTokens > 0 {
		maxTokensInput.SetValue(fmt.Sprintf("%d", cfg.MaxTokens))
	}
}

func settingsPage() ui.View {
	t := curTheme()
	if webBuild {
		header := ui.VStack(
			overline(t, "PREFERENCES"),
			ui.Text("Settings").Headline(),
		).Spacing(2)
		return page(t, settingsScrollList, header, desktopOnlyNote(t))
	}
	temp := aiTemperature.Get()

	keyCaption := "Kept in memory only, never saved to disk. Leave blank to use the ANTHROPIC_API_KEY environment variable."
	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		keyCaption = "ANTHROPIC_API_KEY is set in the environment. A key entered here overrides it for this session only."
	}

	field := func(label, help string, input ui.View) ui.View {
		return ui.VStack(
			ui.Text(label).Bold(),
			ui.Text(help).Small().Color(mutedText(t)),
			ui.FixedSpacer(0, 6),
			input,
		).Spacing(2)
	}
	section := func(title, desc string, fields ...ui.View) ui.View {
		views := []ui.View{ui.Text(title).Subtitle(), ui.Text(desc).Small().Color(mutedText(t)), ui.FixedSpacer(0, 10)}
		for i, f := range fields {
			if i > 0 {
				views = append(views, ui.FixedSpacer(0, 14))
			}
			views = append(views, f)
		}
		return card(t, ui.VStack(views...).Spacing(2))
	}

	status := aiStatus.Get()
	statusView := chip(cautionColor(t), "Loading…")
	switch {
	case strings.HasPrefix(status, "ready:"):
		statusView = chip(t.Palette.Success, "Connected: "+strings.TrimSpace(strings.TrimPrefix(status, "ready:")))
	case strings.HasPrefix(status, "error:"):
		statusView = chip(t.Palette.Error, strings.TrimSpace(strings.TrimPrefix(status, "error:")))
	}

	header := ui.VStack(
		overline(t, "PREFERENCES"),
		ui.HStack(ui.Text("Settings").Headline(), ui.Spacer(), statusView).Center(),
		ui.Text("Choose how the AI assistant runs. Saved to ~/.config/pingo/settings.json (API keys never are).").Color(mutedText(t)),
	).Spacing(2)

	return page(t, settingsScrollList, header,
		section("AI provider", "Pingo detects local and cloud models automatically, or you can pick one.",
			field("Provider", "\"auto\" tries Yzma (local GGUF), Ollama, then Anthropic.", ui.Style(providerDropdown).Width(settingsFieldWidth)),
			field("Model", "Model name for Ollama or Anthropic, e.g. qwen2.5-coder or claude-sonnet-5-5.", ui.Style(modelInput).Width(settingsFieldWidth)),
			field("Ollama host", "Base URL of the Ollama server.", ui.Style(ollamaHostInput).Width(settingsFieldWidth)),
		),
		section("Credentials", "Only needed for the Anthropic provider.",
			field("Anthropic API key", keyCaption, ui.Style(apiKeyInput).Width(settingsFieldWidth)),
		),
		section("Generation", "Trade creativity for consistency, and cap reply length.",
			field("Temperature", fmt.Sprintf("0 = deterministic, 1 = creative. Current: %.2f", temp), ui.Style(temperatureSlider).Width(settingsFieldWidth)),
			field("Max tokens", "Maximum tokens per AI response (default 256).", ui.Style(maxTokensInput).Width(settingsFieldWidth)),
		),
		ui.HStack(ui.Spacer(), ui.Button("Apply & restart AI").OnClick(applyAISettings)),
	)
}

func applyAISettings() {
	cfg := ai.DefaultConfig()
	cfg.SystemPrompt = pingoSystemPrompt()

	cfg.Temperature = aiTemperature.Get()

	provider := aiProviderChoice.Get()
	if provider != "auto" {
		cfg.ProviderConfig.Provider = provider
	}

	if m := modelInput.Value(); m != "" {
		cfg.ProviderConfig.Model = m
	}

	if h := ollamaHostInput.Value(); h != "" {
		cfg.ProviderConfig.OllamaHost = h
	}

	// API key: use input value if provided, otherwise fall back to env var
	// (the ai package reads ANTHROPIC_API_KEY automatically if AnthropicKey is empty)
	if k := apiKeyInput.Value(); k != "" {
		cfg.ProviderConfig.AnthropicKey = k
	}

	var maxTokens int
	if t := maxTokensInput.Value(); t != "" {
		if _, err := fmt.Sscanf(t, "%d", &maxTokens); err == nil && maxTokens > 0 {
			cfg.MaxTokens = maxTokens
		}
	}

	engine = ai.NewEngine(cfg)
	assistant = ai.NewAssistant("Pingo", engine)
	chatPanel = ai.NewChatPanel(assistant)

	aiStatus.Set("loading")
	assistant.LoadAsync(func(err error) {
		if err != nil {
			aiStatus.Set("error: " + err.Error())
		} else {
			aiStatus.Set("ready: " + engine.ProviderName())
		}
	})

	// Persist non-secret settings to disk
	appCfg := AppConfig{
		Provider:    provider,
		Model:       modelInput.Value(),
		OllamaHost:  ollamaHostInput.Value(),
		Temperature: aiTemperature.Get(),
		MaxTokens:   maxTokens,
	}
	_ = saveConfig(appCfg)
}
