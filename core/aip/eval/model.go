package eval

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"dintal.io/harvest/aip/function"
)

// Only an explicitly selected model group can contact this endpoint. Neither
// credentials nor endpoint URLs are read from the suite or stored in receipts.
func (r *run) modelCycles(st Step) error {
	endpoint, model := os.Getenv("COGNITIVE_EVAL_MODEL_URL"), os.Getenv("COGNITIVE_EVAL_MODEL")
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || model == "" || st.Question == "" || st.Cycles == nil ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))) {
		return fmt.Errorf("%w: model needs a question and an explicit HTTPS or local chat completions endpoint and model", ErrMissing)
	}
	type call struct {
		ID       string `json:"id"`
		Type     string `json:"type"`
		Function struct {
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
		} `json:"function"`
	}
	type message struct {
		Role    string `json:"role"`
		Content string `json:"content,omitempty"`
		Calls   []call `json:"tool_calls,omitempty"`
		ToolID  string `json:"tool_call_id,omitempty"`
	}
	b, ok := function.RegisteredGraph("cycles")
	if !ok {
		return ErrMissing
	}
	tool := map[string]any{"name": b.Spec.ID, "description": "在当前授权范围查询指定时点的担保闭环", "parameters": map[string]any{"type": "object", "properties": map[string]any{"as_of": map[string]any{"type": "string", "enum": []string{st.AsOf}}}, "required": []string{"as_of"}, "additionalProperties": false}}
	messages := []message{{Role: "system", Content: "必须调用工具。业务时点为 " + st.AsOf + "。只返回工具回执中的 JSON 对象，含 run_id 和 cycles。"}, {Role: "user", Content: st.Question}}
	client := http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ask := func(ctx context.Context, first bool) (message, error) {
		data := map[string]any{"model": model, "messages": messages, "temperature": 0}
		if first {
			data["tools"] = []any{map[string]any{"type": "function", "function": tool}}
		}
		body, e := json.Marshal(data)
		if e != nil {
			return message{}, e
		}
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if e != nil {
			return message{}, ErrMissing
		}
		req.Header.Set("Content-Type", "application/json")
		if key := os.Getenv("COGNITIVE_EVAL_MODEL_KEY"); key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		resp, e := client.Do(req)
		if e != nil {
			return message{}, fmt.Errorf("%w: model request failed", ErrMissing)
		}
		defer resp.Body.Close()
		var result struct{ Choices []struct{ Message message } }
		if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result) != nil || len(result.Choices) != 1 {
			return message{}, fmt.Errorf("%w: invalid model response (%d)", ErrMissing, resp.StatusCode)
		}
		reply := result.Choices[0].Message
		r.Trace = append(r.Trace, map[string]any{"model": model, "skill": b.SkillID, "reply": reply})
		return reply, nil
	}
	reply, err := ask(r.ctx, true)
	if err != nil {
		return err
	}
	if len(reply.Calls) != 1 || reply.Role != "assistant" || reply.Content != "" {
		return fmt.Errorf("expected a single tool call")
	}
	c := reply.Calls[0]
	var args map[string]string
	if c.ID == "" || c.Type != "function" || c.Function.Name != b.Spec.ID || json.Unmarshal([]byte(c.Function.Arguments), &args) != nil || len(args) != 1 || args["as_of"] != st.AsOf {
		return fmt.Errorf("invalid tool arguments")
	}
	out, err := r.cycles(st, nil)
	if err != nil {
		return err
	}
	answer := map[string]any{"run_id": out.FunctionRun.RunID, "cycles": len(out.Cycles)}
	raw, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	msg := message{Role: "tool", ToolID: c.ID, Content: string(raw)}
	r.Trace = append(r.Trace, msg)
	messages = append(messages, reply, msg)
	result, err := ask(r.ctx, false)
	if err != nil {
		return err
	}
	var got map[string]any
	if len(result.Calls) > 0 || result.Role != "assistant" || json.Unmarshal([]byte(result.Content), &got) != nil || !equal(got, answer) {
		return fmt.Errorf("answer not grounded in query receipt")
	}
	return nil
}
