package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	aipllm "dintal.io/harvest/aip/llm"
)

// SkillPhase represents the protocol-enforced execution stage of an active Ontology Skill.
type SkillPhase string

const (
	// PhaseClarificationRequired narrows the tool surface strictly to "ask_user"
	// when parameters are missing or multiple homonym entities exist.
	PhaseClarificationRequired SkillPhase = "clarification_required"
	// PhaseFirstToolRequired forces the first tool call to be the Skill's pinned Function.
	PhaseFirstToolRequired SkillPhase = "first_tool_required"
	// PhaseControlledTools allows only the Skill's declared whitelist (out-of-whitelist
	// calls escalate to interactive approval instead of running silently).
	PhaseControlledTools SkillPhase = "controlled_tools"
	// PhaseFinalExplanation exposes zero tools during terminal prose synthesis.
	PhaseFinalExplanation SkillPhase = "final_explanation"
)

var ErrMissingSkillContract = errors.New("skill execution contract missing required identity or pinned first tool")

// ToolCall represents a single model-requested tool invocation in a turn.
type ToolCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// SkillExecutionContract pairs a Skill version with its immutable runtime tool gates.
type SkillExecutionContract struct {
	SkillID           string   `json:"skill_id"`
	SkillVersion      string   `json:"skill_version"`
	OwnerNamespace    string   `json:"owner_namespace"`
	ControlsExecution bool     `json:"controls_execution"`
	RequiredFirstTool string   `json:"required_first_tool,omitempty"`
	AllowedTools      []string `json:"allowed_tools,omitempty"`
	StrictWhitelist   bool     `json:"strict_whitelist"`
}

// Validate enforces fail-closed admission: a controlled Skill without identity,
// version, or required first/allowed tool is rejected before any model/tool traffic.
func (c SkillExecutionContract) Validate() error {
	if strings.TrimSpace(c.SkillID) == "" || strings.TrimSpace(c.SkillVersion) == "" {
		return fmt.Errorf("%w: skill_id and skill_version are mandatory", ErrMissingSkillContract)
	}
	if c.ControlsExecution && strings.TrimSpace(c.RequiredFirstTool) == "" && len(c.AllowedTools) == 0 {
		return fmt.Errorf("%w: controlled skill %s@%s must declare required_first_tool or allowed_tools", ErrMissingSkillContract, c.SkillID, c.SkillVersion)
	}
	return nil
}

// Digest computes a deterministic SHA-256 fingerprint of the frozen SkillExecutionContract.
func (c SkillExecutionContract) Digest() string {
	norm := c
	norm.AllowedTools = append([]string(nil), c.AllowedTools...)
	sort.Strings(norm.AllowedTools)
	raw, _ := json.Marshal(norm)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// TurnSurfaceReceipt records the exact protocol-narrowed tool surface active on a turn.
type TurnSurfaceReceipt struct {
	SkillID        string     `json:"skill_id"`
	SkillVersion   string     `json:"skill_version"`
	Phase          SkillPhase `json:"phase"`
	SurfaceKey     string     `json:"surface_key"`
	VisibleTools   []string   `json:"visible_tools"`
	ContractDigest string     `json:"contract_digest"`
}

// ProjectToolSurface narrows baseDefs according to phase and contract, returning
// the detached tool definitions, a cache-safe surface key, and any contract error.
func ProjectToolSurface(
	phase SkillPhase,
	contract SkillExecutionContract,
	baseDefs []aipllm.ToolDefinition,
) ([]aipllm.ToolDefinition, string, error) {
	if err := contract.Validate(); err != nil {
		return nil, "", err
	}

	allowed := make(map[string]bool)
	key := ""

	switch phase {
	case PhaseClarificationRequired:
		allowed["ask_user"] = true
		key = "+required-user-question"
	case PhaseFinalExplanation:
		return nil, "+skill-final-text", nil
	case PhaseFirstToolRequired:
		first := strings.TrimSpace(contract.RequiredFirstTool)
		if first == "" {
			return nil, "", fmt.Errorf("%w: phase first_tool_required needs required_first_tool", ErrMissingSkillContract)
		}
		allowed[first] = true
		key = "+skill-first:" + first
	case PhaseControlledTools:
		if !contract.StrictWhitelist && len(contract.AllowedTools) == 0 {
			return aipllm.NormalizeDeferredSurface(baseDefs), "", nil
		}
		names := append([]string(nil), contract.AllowedTools...)
		if contract.RequiredFirstTool != "" {
			names = append(names, contract.RequiredFirstTool)
		}
		sort.Strings(names)
		uniq := make([]string, 0, len(names))
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name != "" && !allowed[name] {
				allowed[name] = true
				uniq = append(uniq, name)
			}
		}
		key = "+skill-allowed:" + strings.Join(uniq, ",")
	default:
		return nil, "", fmt.Errorf("unknown skill phase %q", phase)
	}

	filtered := make([]aipllm.ToolDefinition, 0, len(allowed))
	for _, def := range baseDefs {
		if allowed[def.Name] {
			filtered = append(filtered, def)
		}
	}
	return aipllm.NormalizeDeferredSurface(filtered), key, nil
}

// BuildTurnSurfaceReceipt projects the tool surface and packages an auditable TurnSurfaceReceipt.
func BuildTurnSurfaceReceipt(
	phase SkillPhase,
	contract SkillExecutionContract,
	baseDefs []aipllm.ToolDefinition,
) (*TurnSurfaceReceipt, error) {
	defs, key, err := ProjectToolSurface(phase, contract, baseDefs)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(defs))
	for _, d := range defs {
		names = append(names, d.Name)
	}
	return &TurnSurfaceReceipt{
		SkillID:        contract.SkillID,
		SkillVersion:   contract.SkillVersion,
		Phase:          phase,
		SurfaceKey:     key,
		VisibleTools:   names,
		ContractDigest: contract.Digest(),
	}, nil
}

// ValidateTurnToolCalls checks incoming model tool calls against the active SkillPhase.
// A non-empty violation string blocks the batch immediately. In PhaseControlledTools,
// out-of-whitelist calls are returned in escalatedCallIDs so the host forces human approval.
func ValidateTurnToolCalls(
	phase SkillPhase,
	contract SkillExecutionContract,
	calls []ToolCall,
) (violation string, escalatedCallIDs map[string]bool) {
	switch phase {
	case PhaseClarificationRequired:
		for _, call := range calls {
			if call.Name != "ask_user" {
				return fmt.Sprintf("当前缺参或存在同名主体歧义，本轮只允许调用 ask_user，拒绝执行 %s", call.Name), nil
			}
		}
		return "", nil
	case PhaseFinalExplanation:
		if len(calls) > 0 {
			return fmt.Sprintf("技能计算已完成，最终解读阶段禁止调用工具 %s", calls[0].Name), nil
		}
		return "", nil
	case PhaseFirstToolRequired:
		if len(calls) == 0 {
			return fmt.Sprintf("技能 %s@%s 首轮必须先调用绑定函数 %s", contract.SkillID, contract.SkillVersion, contract.RequiredFirstTool), nil
		}
		for _, call := range calls {
			if call.Name != contract.RequiredFirstTool {
				return fmt.Sprintf("技能首轮只允许调用锁定函数 %s，拒绝执行 %s", contract.RequiredFirstTool, call.Name), nil
			}
		}
		return "", nil
	case PhaseControlledTools:
		if !contract.StrictWhitelist {
			return "", nil
		}
		allowed := make(map[string]bool, len(contract.AllowedTools)+1)
		if contract.RequiredFirstTool != "" {
			allowed[contract.RequiredFirstTool] = true
		}
		for _, name := range contract.AllowedTools {
			if name != "" {
				allowed[name] = true
			}
		}
		for _, call := range calls {
			if !allowed[call.Name] {
				if escalatedCallIDs == nil {
					escalatedCallIDs = make(map[string]bool)
				}
				escalatedCallIDs[call.ID] = true
			}
		}
		return "", escalatedCallIDs
	default:
		return fmt.Sprintf("未知技能执行阶段 %s", phase), nil
	}
}
