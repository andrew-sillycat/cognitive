package llm

import (
	"regexp"
	"strings"
)

// TextualToolRecoveryPrompt instructs the model to resubmit via the native tool
// channel once when it emitted an unquoted textual <tool_call> hallucination.
const TextualToolRecoveryPrompt = "\n[工具调用未执行] 上一条回复把工具调用写成了普通正文标签，系统未执行任何操作。请仅通过本轮提供的原生工具接口提交所需调用；不要在正文中伪造标签，也不要声称未执行的操作已经完成。"

var (
	textualToolCallOpener  = regexp.MustCompile(`(?i)^<tool_call[\t ]+[^>\r\n]*\bname[\t ]*=`)
	bareToolCallsBlockTag  = regexp.MustCompile(`(?i)^<tool_calls[\t ]*>`)
	dsmlInvokeHallucinated = regexp.MustCompile(`(?i)^<｜DSML｜function_calls>`)
)

// HasTextualToolAttempt detects standalone, unquoted <tool_call name=...>,
// <tool_calls>, or DSML function-call markup outside Markdown code fences.
// Fenced code blocks (``` or ~~~) and 4-space/tab-indented examples remain
// ordinary documentation text and are never flagged.
func HasTextualToolAttempt(content string) bool {
	if !strings.Contains(content, "<") {
		return false
	}
	var fence byte
	var fenceLen int
	rem := content
	for rem != "" {
		line, rest, _ := strings.Cut(rem, "\n")
		rem = rest
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > 0 && (trimmed[0] == '`' || trimmed[0] == '~') {
			n := 1
			for n < len(trimmed) && trimmed[n] == trimmed[0] {
				n++
			}
			if fence != 0 {
				if trimmed[0] == fence && n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
					fence, fenceLen = 0, 0
				}
			} else if n >= 3 {
				fence, fenceLen = trimmed[0], n
			}
			continue
		}
		if fence != 0 || strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") {
			continue
		}
		if textualToolCallOpener.MatchString(trimmed) ||
			bareToolCallsBlockTag.MatchString(trimmed) ||
			dsmlInvokeHallucinated.MatchString(trimmed) {
			return true
		}
	}
	return false
}
