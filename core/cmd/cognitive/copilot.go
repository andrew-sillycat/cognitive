package main

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/reasoning"
	"dintal.io/harvest/internal/demo/provider"
)

// The demo must never inherit the general-purpose LLM or its credential.
func copilotModels(cfg provider.Config, addr, authMode string) ([]copilot.ModelPair, error) {
	demo := authDisabled(authMode)
	if demo && (!allowLocalBrowserDemo(addr, authMode) || cfg.Copilot == nil || !cfg.Copilot.AllowLocalDemo) {
		return nil, nil
	}
	var endpoints []provider.CopilotEndpoint
	if cfg.Copilot != nil {
		endpoints = append([]provider.CopilotEndpoint{cfg.Copilot.CopilotEndpoint}, cfg.Copilot.Alternatives...)
	} else if cfg.LLM.BaseURL != "" && cfg.LLM.APIKey != "" && cfg.LLM.Model != "" {
		endpoints = []provider.CopilotEndpoint{{LLMConfig: cfg.LLM}}
	}
	seen := make(map[string]bool)
	var models []copilot.ModelPair
	for _, endpoint := range endpoints {
		pair, err := copilotEndpoint(endpoint, demo)
		if err != nil {
			return nil, err
		}
		id := strings.TrimSpace(endpoint.Model)
		if seen[id] {
			return nil, errors.New("duplicate copilot model name")
		}
		seen[id] = true
		models = append(models, pair)
	}
	return models, nil
}

func copilotEndpoint(settings provider.CopilotEndpoint, demo bool) (copilot.ModelPair, error) {
	client := reasoning.OpenAIChatClient{
		BaseURL:        strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/"),
		APIKey:         strings.TrimSpace(settings.APIKey),
		Model:          strings.TrimSpace(settings.Model),
		MaxTokens:      settings.MaxTokens,
		EnableThinking: settings.EnableThinking,
		SystemPrompt:   copilot.SystemPrompt,
	}
	u, err := url.Parse(client.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || client.Model == "" || client.MaxTokens < 0 ||
		settings.TimeoutSeconds < 0 || settings.TimeoutSeconds > 86400 || settings.ContextWindow < 0 ||
		settings.ContextWindow > 0 && (settings.ContextWindow <= client.MaxTokens || client.MaxTokens == 0) {
		return copilot.ModelPair{}, errors.New("invalid copilot endpoint, model, timeout or token limits")
	}
	// Only server configuration chooses the exact address. Neither caller URLs,
	// HTTP proxy environment variables nor redirects may change the LAN target.
	ip := net.ParseIP(u.Hostname())
	if demo || client.APIKey == "" || settings.AllowPrivateNetwork {
		if !ip.IsLoopback() && !(settings.AllowPrivateNetwork && ip.IsPrivate()) {
			return copilot.ModelPair{}, errors.New("copilot requires a loopback IP or an explicitly enabled private IP")
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.Proxy = nil
		client.Client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	if settings.Tokenizer != "" || settings.ContextWindow != 0 {
		if settings.Tokenizer != "llama.cpp" || settings.ContextWindow == 0 || !strings.HasSuffix(client.BaseURL, "/v1") {
			return copilot.ModelPair{}, errors.New("llama.cpp token counting requires a context window and /v1 endpoint")
		}
		client.LlamaContextWindow = settings.ContextWindow
	}
	scene := client
	scene.SystemPrompt = copilot.SceneSystemPrompt
	router := client
	router.SystemPrompt = copilot.GraphRouterPrompt
	return copilot.ModelPair{Chat: &client, Scene: &scene, Router: &router, Timeout: time.Duration(settings.TimeoutSeconds) * time.Second, ContextWindow: settings.ContextWindow}, nil
}

// dshApprovedModels builds validated, non-floating LLM gateway routes for the
// DeepSeek Harness (@deepseek-ai/dsh) Ontology Agent runtime using the same
// loopback / explicit private-network security policy as copilotModels.
func dshApprovedModels(cfg provider.Config, addr, authMode string) []dshbridge.ApprovedModel {
	demo := authDisabled(authMode)
	if demo && (!allowLocalBrowserDemo(addr, authMode) || cfg.Copilot == nil || !cfg.Copilot.AllowLocalDemo) {
		return nil
	}
	var endpoints []provider.CopilotEndpoint
	if cfg.Copilot != nil {
		endpoints = append([]provider.CopilotEndpoint{cfg.Copilot.CopilotEndpoint}, cfg.Copilot.Alternatives...)
	} else if cfg.LLM.BaseURL != "" && cfg.LLM.APIKey != "" && cfg.LLM.Model != "" {
		endpoints = []provider.CopilotEndpoint{{LLMConfig: cfg.LLM}}
	}
	var out []dshbridge.ApprovedModel
	seen := map[string]bool{}
	for _, ep := range endpoints {
		modelID := strings.TrimSpace(ep.Model)
		if dshbridge.IsFloatingModelID(modelID) {
			continue
		}
		if _, err := copilotEndpoint(ep, demo); err != nil {
			continue
		}
		baseURL := strings.TrimRight(strings.TrimSpace(ep.BaseURL), "/")
		providerID := "cognitive-gateway"
		switch {
		case strings.Contains(strings.ToLower(modelID), "pangu") || strings.Contains(baseURL, ":8787"):
			providerID = "pangu"
		case strings.Contains(strings.ToLower(modelID), "deepseek"):
			providerID = "deepseek"
		case strings.Contains(strings.ToLower(modelID), "qwen"):
			providerID = "qwen"
		case strings.Contains(strings.ToLower(modelID), "glm"):
			providerID = "glm"
		}
		key := providerID + "/" + modelID
		if seen[key] {
			continue
		}
		seen[key] = true
		timeoutMS := ep.TimeoutSeconds * 1000
		if timeoutMS <= 0 {
			timeoutMS = 120000
		}
		out = append(out, dshbridge.ApprovedModel{
			Provider:       providerID,
			ID:             modelID,
			Name:           modelID,
			BaseURL:        baseURL,
			APIKey:         strings.TrimSpace(ep.APIKey),
			ContextWindow:  ep.ContextWindow,
			MaxTokens:      ep.MaxTokens,
			TimeoutMS:      timeoutMS,
			EnableThinking: ep.EnableThinking != nil && *ep.EnableThinking,
		})
	}
	return out
}
