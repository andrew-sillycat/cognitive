package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/reasoning"
)

func TestCopilotLocalProxyIsExplicitAndIndependent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(`llm:
  base_url: https://example.invalid/v1
  model: shared
  api_key: unrelated
copilot:
  base_url: http://127.0.0.1:8787/v1/
  model: Pangu_505B_ultra
  max_tokens: 2048
  allow_local_demo: true
`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadLLMConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	const addr = "127.0.0.1:9902"
	for _, mode := range []string{"disabled", "oidc"} {
		models, err := copilotModels(cfg, addr, mode)
		if err != nil || len(models) != 1 {
			t.Fatalf("%s: missing proxy clients: %v", mode, err)
		}
		client := models[0].Chat.(*reasoning.OpenAIChatClient)
		if client.Model != "Pangu_505B_ultra" || client.BaseURL != "http://127.0.0.1:8787/v1" ||
			client.APIKey != "" || client.MaxTokens != 2048 || client.SystemPrompt != copilot.SystemPrompt ||
			models[0].Scene.(*reasoning.OpenAIChatClient).SystemPrompt != copilot.SceneSystemPrompt {
			t.Fatal("client settings or prompts leaked between providers")
		}
		if !errors.Is(client.Client.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
			t.Fatal("proxy should not follow redirects")
		}
	}
	if a, _ := copilotModels(cfg, ":9902", "off"); len(a) != 0 {
		t.Fatal("non-loopback listener enabled local model")
	}
	cfg.Copilot.AllowLocalDemo = false
	if a, _ := copilotModels(cfg, addr, "disabled"); len(a) != 0 {
		t.Fatal("demo must opt in")
	}
	cfg.Copilot.AllowLocalDemo = true
	cfg.Copilot.BaseURL = "https://example.invalid/v1"
	for _, mode := range []string{"disabled", "oidc"} {
		if a, err := copilotModels(cfg, addr, mode); err == nil || len(a) != 0 {
			t.Fatal("invalid remote override must not use the shared provider")
		}
	}
	cfg.Copilot.APIKey = "separate"
	if a, err := copilotModels(cfg, addr, "disabled"); err == nil || len(a) != 0 {
		t.Fatal("remote model allowed for demo")
	}
	cfg.Copilot = nil
	if a, _ := copilotModels(cfg, addr, "disabled"); len(a) != 0 {
		t.Fatal("demo inherited the general provider")
	}
	a, err := copilotModels(cfg, addr, "trusted_header")
	if err != nil || len(a) != 1 || a[0].Chat.(*reasoning.OpenAIChatClient).Model != "shared" {
		t.Fatal("authenticated service lost its existing provider")
	}
}

func TestCopilotPrivateModelIsOptInAndHasIndependentLimits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(`copilot:
  allow_local_demo: true
  base_url: http://192.168.1.20:18080/v1
  model: qwen4-35b-a3b
  max_tokens: 1024
  context_window: 262144
  tokenizer: llama.cpp
  enable_thinking: false
  timeout_seconds: 7200
  alternatives:
    - base_url: http://127.0.0.1:8787/v1
      model: Pangu_505B_ultra
`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadLLMConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	load := func() ([]copilot.ModelPair, error) {
		return copilotModels(cfg, "127.0.0.1:9902", "disabled")
	}
	if _, err := load(); err == nil {
		t.Fatal("LAN endpoints require an explicit opt-in")
	}
	cfg.Copilot.AllowPrivateNetwork = true
	models, err := load()
	if err != nil || len(models) != 2 {
		t.Fatalf("missing configured models: %v", err)
	}
	qwen := models[0].Chat.(*reasoning.OpenAIChatClient)
	pangu := models[1].Chat.(*reasoning.OpenAIChatClient)
	if qwen.LlamaContextWindow != 262144 || qwen.MaxTokens != 1024 || qwen.EnableThinking == nil || *qwen.EnableThinking ||
		models[0].Timeout != 2*time.Hour || models[0].ContextWindow != 262144 ||
		pangu.LlamaContextWindow != 0 || pangu.EnableThinking != nil || models[1].Timeout != 0 ||
		qwen.Client.Transport.(*http.Transport).Proxy != nil || !errors.Is(qwen.Client.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
		t.Fatal("incorrect model-specific context, generation or transport settings")
	}
	cfg.Copilot.Alternatives[0].Model = cfg.Copilot.Model
	if _, err := load(); err == nil {
		t.Fatal("ambiguous model name accepted")
	}
	cfg.Copilot.Alternatives = nil
	for _, address := range []string{"http://example.invalid/v1", "http://203.0.113.9/v1", "http://169.254.0.1/v1"} {
		cfg.Copilot.BaseURL = address
		if _, err := load(); err == nil {
			t.Fatal("LAN opt-in accepted a host outside private networks")
		}
	}
}
