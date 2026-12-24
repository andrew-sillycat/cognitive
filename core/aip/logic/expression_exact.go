package logic

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
)

// EvalExactExpression uses the ordinary parser, with exact intermediate
// fractions and a checked integer result. Only round() may discard a fraction.
func EvalExactExpression(expr string, facts map[string]any) (any, error) {
	if len(expr) > 8192 {
		return nil, fmt.Errorf("expression: exact expression too long")
	}
	toks, err := lexExpr(expr)
	if err != nil {
		return nil, err
	}
	if len(toks) > 1024 {
		return nil, fmt.Errorf("expression: too many tokens")
	}
	p := exprParser{tokens: toks, facts: facts, exact: true}
	v, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.pos != len(toks) {
		return nil, fmt.Errorf("expression: unexpected token %q", toks[p.pos].text)
	}
	if r, ok := v.(*big.Rat); ok {
		if !r.IsInt() || !r.Num().IsInt64() {
			return nil, fmt.Errorf("expression: non-integral or overflowing financial result")
		}
		return r.Num().Int64(), nil
	}
	return v, nil
}

func exactLiteral(text string) (any, error) {
	if len(text) <= 128 {
		if v, ok := new(big.Rat).SetString(text); ok {
			return v, nil
		}
	}
	return nil, fmt.Errorf("expression: invalid financial literal")
}

func exactFact(v any) (any, error) {
	switch n := v.(type) {
	case bool, string:
		return n, nil
	case int64:
		return new(big.Rat).SetInt64(n), nil
	case int:
		return new(big.Rat).SetInt64(int64(n)), nil
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return new(big.Rat).SetInt64(i), nil
		}
	case float64:
		// Accept only exactly representable JSON integers at the API boundary.
		if math.Trunc(n) == n && math.Abs(n) <= 1<<53-1 {
			return new(big.Rat).SetInt64(int64(n)), nil
		}
	}
	return nil, fmt.Errorf("expression: expected an exact integer or scalar")
}

func exactBinary(op string, left, right any) (any, error) {
	l, ok := left.(*big.Rat)
	r, rok := right.(*big.Rat)
	if !ok || !rok {
		if !ok && !rok && (op == "==" || op == "!=") {
			return compareValues(op, left, right)
		}
		return nil, fmt.Errorf("expression: %s expects exact numeric operands", op)
	}
	out := new(big.Rat)
	switch op {
	case "+":
		out.Add(l, r)
	case "-":
		out.Sub(l, r)
	case "*":
		out.Mul(l, r)
	case "/", "%":
		if r.Sign() == 0 {
			return nil, fmt.Errorf("expression: division by zero")
		}
		out.Quo(l, r)
		if op == "%" {
			q := new(big.Int).Quo(out.Num(), out.Denom())
			out.Sub(l, out.Mul(out.SetInt(q), r))
		}
	case ">":
		return l.Cmp(r) > 0, nil
	case ">=":
		return l.Cmp(r) >= 0, nil
	case "<":
		return l.Cmp(r) < 0, nil
	case "<=":
		return l.Cmp(r) <= 0, nil
	case "==":
		return l.Cmp(r) == 0, nil
	case "!=":
		return l.Cmp(r) != 0, nil
	default:
		return nil, fmt.Errorf("expression: unsupported exact operation %q", op)
	}
	if out.Num().BitLen() > 4096 || out.Denom().BitLen() > 4096 {
		return nil, fmt.Errorf("expression: precision budget exceeded")
	}
	return out, nil
}

func exactCall(name string, args []any) (any, error) {
	if name == "len" || name == "date_diff" {
		for _, a := range args {
			if !isString(a) {
				return nil, fmt.Errorf("expression: %s expects text", name)
			}
		}
		v, err := callWhitelistFn(name, args)
		if err != nil {
			return nil, err
		}
		return exactFact(v)
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("expression: missing arguments")
	}
	values := make([]*big.Rat, len(args))
	for i, a := range args {
		r, ok := a.(*big.Rat)
		if !ok {
			return nil, fmt.Errorf("expression: %s expects numbers", name)
		}
		values[i] = r
	}
	v := values[0]
	switch name {
	case "min", "max":
		for _, r := range values[1:] {
			if name == "min" && r.Cmp(v) < 0 || name == "max" && r.Cmp(v) > 0 {
				v = r
			}
		}
		return v, nil
	case "abs":
		if len(args) == 1 {
			return new(big.Rat).Abs(v), nil
		}
	case "round":
		if len(args) == 1 || len(args) == 2 && values[1].Sign() == 0 {
			// Ties round away from zero, including negative amounts.
			n := new(big.Int).Abs(v.Num())
			n.Add(n, new(big.Int).Rsh(new(big.Int).Set(v.Denom()), 1))
			n.Quo(n, v.Denom())
			if v.Sign() < 0 {
				n.Neg(n)
			}
			return new(big.Rat).SetInt(n), nil
		}
	}
	return nil, fmt.Errorf("expression: unsupported exact call or precision %q", name)
}
