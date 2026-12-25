package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	defaultIdenticalCallLimit  = 4
	defaultArgParseStreakLimit = 4
	defaultNoProgressHintLimit = 3
	noProgressHintMarker       = "[NO PROGRESS]"
	seenCallCap                = 4096
)

// ToolErrorKind classifies tool outcomes so human refusals and cancellations
// are never miscounted as model looping bugs.
type ToolErrorKind string

const (
	ErrKindNone        ToolErrorKind = ""
	ErrKindExecution   ToolErrorKind = "execution_error"
	ErrKindPolicy      ToolErrorKind = "policy_denied"
	ErrKindArgParse    ToolErrorKind = "arg_parse_error"
	ErrKindUserDenied  ToolErrorKind = "user_denied"
	ErrKindCancelled   ToolErrorKind = "cancelled"
	ErrKindTurnBreaker ToolErrorKind = "turn_breaker"
)

// ToolRoundObservation captures one tool execution outcome fed into ToolLoopGuard.
type ToolRoundObservation struct {
	ToolCallID string         `json:"tool_call_id"`
	Name       string         `json:"name"`
	Args       map[string]any `json:"args"`
	Content    string         `json:"content"`
	RawOutput  string         `json:"raw_output"`
	IsError    bool           `json:"is_error"`
	ErrorKind  ToolErrorKind  `json:"error_kind,omitempty"`
	Replayed   bool           `json:"replayed,omitempty"`
	Synthetic  bool           `json:"synthetic,omitempty"`
}

// ToolLoopGuardPolicy configures evidence-based loop breaking for a single Run.
type ToolLoopGuardPolicy struct {
	Disabled            bool `json:"disabled,omitempty"`
	IdenticalCallLimit  int  `json:"identical_call_limit,omitempty"`
	ArgParseStreakLimit int  `json:"arg_parse_streak_limit,omitempty"`
	NoProgressHintLimit int  `json:"no_progress_hint_limit,omitempty"`
	NoProgressStopLimit int  `json:"no_progress_stop_limit,omitempty"`
}

func (p ToolLoopGuardPolicy) identicalLimit() int {
	if p.IdenticalCallLimit > 0 {
		return p.IdenticalCallLimit
	}
	return defaultIdenticalCallLimit
}

func (p ToolLoopGuardPolicy) argParseLimit() int {
	if p.ArgParseStreakLimit > 0 {
		return p.ArgParseStreakLimit
	}
	return defaultArgParseStreakLimit
}

func (p ToolLoopGuardPolicy) hintLimit() int {
	switch {
	case p.NoProgressHintLimit < 0:
		return 0
	case p.NoProgressHintLimit > 0:
		return p.NoProgressHintLimit
	default:
		return defaultNoProgressHintLimit
	}
}

// LoopVerdict reports whether the Run may continue or must stop with a deterministic reason.
type LoopVerdict struct {
	Stop        bool   `json:"stop"`
	ErrorCode   string `json:"error_code,omitempty"` // "repeated_tool_failure" | "tool_no_progress"
	Explanation string `json:"explanation,omitempty"`
}

// ToolLoopGuard tracks per-Run failure fingerprints, parse-failure streaks, and stale rounds.
type ToolLoopGuard struct {
	policy           ToolLoopGuardPolicy
	identicalFails   map[string]int
	argParseStreak   map[string]int
	seenSuccessCalls map[string]bool
	hintedTools      map[string]bool
	staleRounds      int
}

// NewToolLoopGuard creates a stateful loop guard for a single Run.
func NewToolLoopGuard(policy ToolLoopGuardPolicy) *ToolLoopGuard {
	return &ToolLoopGuard{
		policy:           policy,
		identicalFails:   make(map[string]int),
		argParseStreak:   make(map[string]int),
		seenSuccessCalls: make(map[string]bool),
		hintedTools:      make(map[string]bool),
	}
}

// ObserveRound inspects one completed batch of tool observations, mutating Content
// with a single [NO PROGRESS] hint when stale rounds reach NoProgressHintLimit,
// and returning a stop LoopVerdict only on hard evidence of no progress.
func (g *ToolLoopGuard) ObserveRound(results []ToolRoundObservation) LoopVerdict {
	if g == nil || g.policy.Disabled || len(results) == 0 {
		return LoopVerdict{}
	}

	// 1. Check stale successful calls before failure fingerprinting.
	if stopVerdict := g.evaluateNoProgress(results); stopVerdict.Stop {
		return stopVerdict
	}

	// 2. Count each identical failure fingerprint at most once per parallel round.
	seenBatchFP := make(map[string]bool, len(results))
	parseFailed := make(map[string]bool)
	parsedOK := make(map[string]bool)

	for _, tr := range results {
		if tr.ErrorKind == ErrKindArgParse {
			parseFailed[tr.Name] = true
			continue
		}
		if reachedTool(tr) {
			parsedOK[tr.Name] = true
		}
		if !countedFailure(tr) {
			continue
		}
		fp := callFingerprint(tr.Name, tr.Args, tr.Content)
		if seenBatchFP[fp] {
			continue
		}
		seenBatchFP[fp] = true
		g.identicalFails[fp]++
		if count := g.identicalFails[fp]; count >= g.policy.identicalLimit() {
			return LoopVerdict{
				Stop:        true,
				ErrorCode:   "repeated_tool_failure",
				Explanation: fmt.Sprintf("工具 %s 使用相同参数重复失败 %d 次且错误信息无变化，已熔断停止。最后错误：%s", tr.Name, count, excerptError(tr.Content)),
			}
		}
	}

	// A parsable call for a tool resets its consecutive arg-parse streak.
	for name := range parsedOK {
		delete(g.argParseStreak, name)
	}
	for name := range parseFailed {
		if parsedOK[name] {
			continue
		}
		g.argParseStreak[name]++
		if count := g.argParseStreak[name]; count >= g.policy.argParseLimit() {
			return LoopVerdict{
				Stop:        true,
				ErrorCode:   "repeated_tool_failure",
				Explanation: fmt.Sprintf("工具 %s 的参数已连续 %d 轮无法解析，已熔断停止。", name, count),
			}
		}
	}
	return LoopVerdict{}
}

func (g *ToolLoopGuard) evaluateNoProgress(results []ToolRoundObservation) LoopVerdict {
	hintLim := g.policy.hintLimit()
	stopLim := g.policy.NoProgressStopLimit
	if hintLim == 0 && stopLim <= 0 {
		return LoopVerdict{}
	}
	if len(g.seenSuccessCalls) > seenCallCap {
		g.seenSuccessCalls = make(map[string]bool)
	}

	var order []string
	lastIdx := make(map[string]int)
	madeProgress := false

	for i, tr := range results {
		if tr.Replayed || tr.Synthetic || tr.IsError || countedFailure(tr) {
			continue
		}
		if _, exists := lastIdx[tr.Name]; !exists {
			order = append(order, tr.Name)
		}
		lastIdx[tr.Name] = i
		key := successCallKey(tr)
		if !g.seenSuccessCalls[key] {
			g.seenSuccessCalls[key] = true
			madeProgress = true
		}
	}

	if len(order) == 0 {
		return LoopVerdict{}
	}
	if madeProgress {
		g.staleRounds = 0
		clear(g.hintedTools)
		return LoopVerdict{}
	}

	g.staleRounds++
	for _, name := range order {
		if hintLim > 0 && g.staleRounds >= hintLim && !g.hintedTools[name] {
			g.hintedTools[name] = true
			idx := lastIdx[name]
			results[idx].Content += fmt.Sprintf(
				"\n\n%s 工具 %s 使用相同参数连续 %d 轮返回相同或空结果，请调整查询条件或明确告知用户当前阻塞项。",
				noProgressHintMarker, name, g.staleRounds,
			)
		}
		if stopLim > 0 && g.staleRounds >= stopLim {
			return LoopVerdict{
				Stop:        true,
				ErrorCode:   "tool_no_progress",
				Explanation: fmt.Sprintf("已连续 %d 轮没有任何工具返回新事实（最后工具：%s），已自动终止。", g.staleRounds, name),
			}
		}
	}
	return LoopVerdict{}
}

func countedFailure(tr ToolRoundObservation) bool {
	if tr.Replayed || tr.Synthetic || !tr.IsError {
		return false
	}
	switch tr.ErrorKind {
	case ErrKindUserDenied, ErrKindCancelled, ErrKindTurnBreaker, ErrKindArgParse:
		return false
	default:
		return true
	}
}

func reachedTool(tr ToolRoundObservation) bool {
	if tr.Replayed || tr.Synthetic {
		return false
	}
	switch tr.ErrorKind {
	case ErrKindUserDenied, ErrKindCancelled, ErrKindTurnBreaker, ErrKindArgParse:
		return false
	default:
		return true
	}
}

func callFingerprint(name string, args map[string]any, content string) string {
	normArgs := args
	if normArgs == nil {
		normArgs = map[string]any{}
	}
	argsJSON, err := json.Marshal(normArgs)
	if err != nil {
		argsJSON = []byte(fmt.Sprintf("%v", normArgs))
	}
	h := sha256.New()
	h.Write([]byte(name))
	h.Write([]byte{0})
	h.Write(argsJSON)
	h.Write([]byte{0})
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}

func successCallKey(tr ToolRoundObservation) string {
	resDigest := ""
	if !isEmptyToolPayload(tr.RawOutput) {
		sum := sha256.Sum256([]byte(tr.RawOutput))
		resDigest = hex.EncodeToString(sum[:])
	}
	return callFingerprint(tr.Name, tr.Args, resDigest)
}

func isEmptyToolPayload(raw string) bool {
	switch strings.TrimSpace(raw) {
	case "", "map[]", "[]", "{}", "null", "<nil>", `""`:
		return true
	default:
		return false
	}
}

func excerptError(content string) string {
	text := strings.TrimSpace(content)
	if text == "" {
		return "（无错误详情）"
	}
	runes := []rune(text)
	if len(runes) > 240 {
		return string(runes[:240]) + "…"
	}
	return text
}
