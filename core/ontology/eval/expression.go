// Package eval interprets deterministic, side-effect-free expressions.
package eval

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// expression.go —— Logic Expression 的受限表达式求值器。
//
// 治理红线（principle：本体是唯一 Schema 来源 + 可审计）：
// Palantir 的 Ontology Function 是命令式 TypeScript（可写任意代码）；本平台不抄。
// 这里只求值一个「受限表达式」——字段引用 + 算术 + 比较 + 逻辑 + 白名单函数，
// 不支持赋值、循环、外部调用、任意函数定义，保证每次求值确定、无副作用、可复盘。
//
// 值类型只有三种：float64（数值）、string（文本）、bool（真假）。
// 字段引用（如 Equipment.rated_life）从 facts 取值，缺字段直接报错（诚实，不臆造）。

// EvalExpression 对受限表达式求值。facts 是字段名（EntityType.Property 或裸标识符）→ 值。
// 值支持 string / 数值（int/float）/ bool，内部统一按 float64/string/bool 处理。
func EvalExpression(expr string, facts map[string]any) (any, error) {
	toks, err := lexExpr(expr)
	if err != nil {
		return nil, err
	}
	p := &exprParser{tokens: toks, facts: facts}
	v, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.tokens) {
		return nil, fmt.Errorf("expression: 多余的记号 %q", p.tokens[p.pos].text)
	}
	return v, nil
}

// AnalyzeExpression validates the same grammar as execution without evaluating
// values (for example a denominator may be zero only for some inputs).
func AnalyzeExpression(expr string) ([]string, error) {
	if len(expr) > 8192 {
		return nil, fmt.Errorf("expression: expression too long")
	}
	tokens, err := lexExpr(expr)
	if err != nil {
		return nil, err
	}
	if len(tokens) > 1024 {
		return nil, fmt.Errorf("expression: too many tokens")
	}
	p := &exprParser{tokens: tokens, analyze: true, references: map[string]bool{}}
	if _, err := p.parseExpression(); err != nil {
		return nil, err
	}
	if p.pos != len(tokens) {
		return nil, fmt.Errorf("expression: unexpected token %q", tokens[p.pos].text)
	}
	refs := make([]string, 0, len(p.references))
	for ref := range p.references {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	return refs, nil
}

// --- 词法 ---

type exprTokKind int

const (
	tokNumber exprTokKind = iota
	tokString
	tokIdent
	tokOp
	tokLParen
	tokRParen
	tokComma
)

type exprToken struct {
	kind exprTokKind
	text string
}

func lexExpr(s string) ([]exprToken, error) {
	var toks []exprToken
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c == '(':
			toks = append(toks, exprToken{tokLParen, "("})
			i++
		case c == ')':
			toks = append(toks, exprToken{tokRParen, ")"})
			i++
		case c == ',':
			toks = append(toks, exprToken{tokComma, ","})
			i++
		case c == '\'' || c == '"':
			quote := c
			j := i + 1
			var sb strings.Builder
			for j < len(s) && s[j] != quote {
				if s[j] == '\\' && j+1 < len(s) {
					j++
				}
				sb.WriteByte(s[j])
				j++
			}
			if j >= len(s) {
				return nil, fmt.Errorf("expression: 字符串字面量未闭合")
			}
			toks = append(toks, exprToken{tokString, sb.String()})
			i = j + 1
		case c >= '0' && c <= '9' || (c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9'):
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			toks = append(toks, exprToken{tokNumber, s[i:j]})
			i = j
		case isIdentStart(c):
			j := i
			for j < len(s) && isIdentPart(s[j]) {
				j++
			}
			toks = append(toks, exprToken{tokIdent, s[i:j]})
			i = j
		default:
			// 多字符运算符优先
			if op := matchOp(s[i:]); op != "" {
				toks = append(toks, exprToken{tokOp, op})
				i += len(op)
			} else {
				return nil, fmt.Errorf("expression: 无法识别的字符 %q", string(c))
			}
		}
	}
	return toks, nil
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9') || c == '.'
}

// matchOp 匹配已知运算符（长的优先）。未知返回空串。
func matchOp(s string) string {
	for _, op := range []string{"&&", "||", "==", "!=", ">=", "<=", "!", ">", "<", "+", "-", "*", "/", "%"} {
		if strings.HasPrefix(s, op) {
			return op
		}
	}
	return ""
}

// --- 解析 + 求值（递归下降，边解析边算） ---
//
// 优先级（低→高）：|| < && < 比较 < 加减 < 乘除模 < 一元 < primary。

type exprParser struct {
	exact      bool
	tokens     []exprToken
	pos        int
	facts      map[string]any
	analyze    bool
	references map[string]bool
}

func (p *exprParser) peek() (exprToken, bool) {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos], true
	}
	return exprToken{}, false
}

func (p *exprParser) next() exprToken {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *exprParser) parseExpression() (any, error) { return p.parseOr() }

func (p *exprParser) parseOr() (any, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp || t.text != "||" {
			return left, nil
		}
		p.next()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			left = nil
			continue
		}
		lb, err1 := toBool(left)
		rb, err2 := toBool(right)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("expression: || 需要布尔操作数")
		}
		left = lb || rb
	}
}

func (p *exprParser) parseAnd() (any, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp || t.text != "&&" {
			return left, nil
		}
		p.next()
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			left = nil
			continue
		}
		lb, err1 := toBool(left)
		rb, err2 := toBool(right)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("expression: && 需要布尔操作数")
		}
		left = lb && rb
	}
}

func (p *exprParser) parseComparison() (any, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	t, ok := p.peek()
	if !ok || t.kind != tokOp {
		return left, nil
	}
	switch t.text {
	case "==", "!=", ">", ">=", "<", "<=":
		p.next()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			return nil, nil
		}
		if p.exact {
			return exactBinary(t.text, left, right)
		}
		return compareValues(t.text, left, right)
	}
	return left, nil
}

func (p *exprParser) parseAdditive() (any, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp || (t.text != "+" && t.text != "-") {
			return left, nil
		}
		p.next()
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			left = nil
			continue
		}
		// "+" 支持字符串拼接（任一为字符串）。
		if t.text == "+" && (isString(left) || isString(right)) {
			l, r := toStr(left), toStr(right)
			if len(l)+len(r) > 65536 {
				return nil, fmt.Errorf("expression: 字符串计算结果过长")
			}
			left = l + r
			continue
		}
		if p.exact {
			left, err = exactBinary(t.text, left, right)
			if err != nil {
				return nil, err
			}
			continue
		}
		lf, err1 := toFloat(left)
		rf, err2 := toFloat(right)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("expression: %s 需要数值操作数", t.text)
		}
		if t.text == "+" {
			left = lf + rf
		} else {
			left = lf - rf
		}
	}
}

func (p *exprParser) parseMultiplicative() (any, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.peek()
		if !ok || t.kind != tokOp || (t.text != "*" && t.text != "/" && t.text != "%") {
			return left, nil
		}
		p.next()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			left = nil
			continue
		}
		if p.exact {
			left, err = exactBinary(t.text, left, right)
			if err != nil {
				return nil, err
			}
			continue
		}
		lf, err1 := toFloat(left)
		rf, err2 := toFloat(right)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("expression: %s 需要数值操作数", t.text)
		}
		switch t.text {
		case "*":
			left = lf * rf
		case "/":
			if rf == 0 {
				return nil, fmt.Errorf("expression: 除以零")
			}
			left = lf / rf
		case "%":
			if rf == 0 {
				return nil, fmt.Errorf("expression: 模零")
			}
			left = math.Mod(lf, rf)
		}
	}
}

func (p *exprParser) parseUnary() (any, error) {
	t, ok := p.peek()
	if ok && t.kind == tokOp && t.text == "!" {
		p.next()
		v, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			return nil, nil
		}
		b, err := toBool(v)
		if err != nil {
			return nil, fmt.Errorf("expression: ! 需要布尔操作数")
		}
		return !b, nil
	}
	if ok && t.kind == tokOp && t.text == "-" {
		p.next()
		v, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		if p.analyze {
			return nil, nil
		}
		if p.exact {
			zero, _ := exactFact(0)
			return exactBinary("-", zero, v)
		}
		f, err := toFloat(v)
		if err != nil {
			return nil, fmt.Errorf("expression: 一元 - 需要数值操作数")
		}
		return -f, nil
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() (any, error) {
	t, ok := p.peek()
	if !ok {
		return nil, fmt.Errorf("expression: 表达式意外结束")
	}
	switch t.kind {
	case tokNumber:
		p.next()
		if p.exact {
			return exactLiteral(t.text)
		}
		f, err := strconv.ParseFloat(t.text, 64)
		if err != nil {
			return nil, fmt.Errorf("expression: 非法数值 %q", t.text)
		}
		return f, nil
	case tokString:
		p.next()
		return t.text, nil
	case tokLParen:
		p.next()
		v, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if nt, ok := p.peek(); !ok || nt.kind != tokRParen {
			return nil, fmt.Errorf("expression: 缺少右括号")
		}
		p.next()
		return v, nil
	case tokIdent:
		p.next()
		// 函数调用？
		if nt, ok := p.peek(); ok && nt.kind == tokLParen {
			return p.parseCall(t.text)
		}
		// 布尔字面量
		switch t.text {
		case "true":
			return true, nil
		case "false":
			return false, nil
		}
		if p.analyze {
			p.references[t.text] = true
			return nil, nil
		}
		// 字段引用
		v, ok := p.facts[t.text]
		if !ok {
			return nil, fmt.Errorf("expression: 字段 %q 在事实中缺失", t.text)
		}
		if p.exact {
			return exactFact(v)
		}
		return normalizeFact(v), nil
	default:
		return nil, fmt.Errorf("expression: 意外的记号 %q", t.text)
	}
}

// parseCall 解析白名单函数调用。t 已消费到 ident，当前 peek 是 '('。
func (p *exprParser) parseCall(name string) (any, error) {
	p.next() // 吃掉 '('
	var args []any
	if nt, ok := p.peek(); ok && nt.kind == tokRParen {
		p.next()
	} else {
		for {
			a, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			args = append(args, a)
			t, ok := p.peek()
			if !ok {
				return nil, fmt.Errorf("expression: 函数 %s 参数未闭合", name)
			}
			if t.kind == tokComma {
				p.next()
				continue
			}
			if t.kind == tokRParen {
				p.next()
				break
			}
			return nil, fmt.Errorf("expression: 函数 %s 参数分隔错误", name)
		}
	}
	if p.analyze {
		valid := false
		switch name {
		case "min", "max":
			valid = len(args) > 0
		case "abs", "len":
			valid = len(args) == 1
		case "round":
			valid = len(args) >= 1 && len(args) <= 2
		case "date_diff":
			valid = len(args) == 2
		}
		if !valid {
			return nil, fmt.Errorf("expression: unsupported function or argument count: %s", name)
		}
		return nil, nil
	}
	if p.exact {
		return exactCall(name, args)
	}
	return callWhitelistFn(name, args)
}

// callWhitelistFn 白名单函数：min/max/round/abs/len/date_diff。其余一律拒绝。
func callWhitelistFn(name string, args []any) (any, error) {
	switch name {
	case "min", "max":
		if len(args) == 0 {
			return nil, fmt.Errorf("expression: %s 至少需要一个参数", name)
		}
		acc, err := toFloat(args[0])
		if err != nil {
			return nil, err
		}
		for _, a := range args[1:] {
			f, err := toFloat(a)
			if err != nil {
				return nil, err
			}
			if name == "min" && f < acc {
				acc = f
			}
			if name == "max" && f > acc {
				acc = f
			}
		}
		return acc, nil
	case "abs":
		if len(args) != 1 {
			return nil, fmt.Errorf("expression: abs 需要 1 个参数")
		}
		f, err := toFloat(args[0])
		if err != nil {
			return nil, err
		}
		return math.Abs(f), nil
	case "round":
		if len(args) < 1 || len(args) > 2 {
			return nil, fmt.Errorf("expression: round 需要 1 或 2 个参数")
		}
		f, err := toFloat(args[0])
		if err != nil {
			return nil, err
		}
		digits := 0
		if len(args) == 2 {
			d, err := toFloat(args[1])
			if err != nil {
				return nil, err
			}
			digits = int(d)
		}
		p := math.Pow(10, float64(digits))
		return math.Round(f*p) / p, nil
	case "len":
		if len(args) != 1 {
			return nil, fmt.Errorf("expression: len 需要 1 个参数")
		}
		return float64(len([]rune(toStr(args[0])))), nil
	case "date_diff":
		// date_diff(a, b) → a - b 的天数（"2006-01-02"）。
		if len(args) != 2 {
			return nil, fmt.Errorf("expression: date_diff 需要 2 个参数")
		}
		ta, err := parseDate(toStr(args[0]))
		if err != nil {
			return nil, err
		}
		tb, err := parseDate(toStr(args[1]))
		if err != nil {
			return nil, err
		}
		return math.Round(ta.Sub(tb).Hours() / 24), nil
	default:
		return nil, fmt.Errorf("expression: 未知或不允许的函数 %q", name)
	}
}

// --- 值处理 helpers ---

func normalizeFact(v any) any {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case float32:
		return float64(x)
	case float64:
		return x
	case bool:
		return x
	case string:
		return x
	default:
		return fmt.Sprintf("%v", v)
	}
}

func isString(v any) bool { _, ok := v.(string); return ok }

func toStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ToString formats a value using the same deterministic representation used by
// expression evaluation. It is exported for the compatibility adapters that
// still live in the legacy service package.
func ToString(v any) string { return toStr(v) }

func toFloat(v any) (float64, error) {
	switch x := v.(type) {
	case float64:
		return x, nil
	case int:
		return float64(x), nil
	case int64:
		return float64(x), nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0, fmt.Errorf("expression: %q 不是数值", x)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("expression: %v 不是数值", v)
	}
}

func toBool(v any) (bool, error) {
	switch x := v.(type) {
	case bool:
		return x, nil
	default:
		return false, fmt.Errorf("expression: %v 不是布尔", v)
	}
}

func compareValues(op string, left, right any) (any, error) {
	// == / != 支持字符串与布尔的直接比较。
	if op == "==" || op == "!=" {
		if isString(left) || isString(right) {
			eq := toStr(left) == toStr(right)
			if op == "==" {
				return eq, nil
			}
			return !eq, nil
		}
		if lb, ok := left.(bool); ok {
			if rb, ok := right.(bool); ok {
				if op == "==" {
					return lb == rb, nil
				}
				return lb != rb, nil
			}
		}
	}
	lf, err1 := toFloat(left)
	rf, err2 := toFloat(right)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("expression: 比较 %s 需要可比较的操作数", op)
	}
	switch op {
	case "==":
		return lf == rf, nil
	case "!=":
		return lf != rf, nil
	case ">":
		return lf > rf, nil
	case ">=":
		return lf >= rf, nil
	case "<":
		return lf < rf, nil
	case "<=":
		return lf <= rf, nil
	}
	return nil, fmt.Errorf("expression: 未知比较运算符 %q", op)
}

func parseDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{"2006-01-02", "2006/01/02", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("expression: 无法解析日期 %q", s)
}
