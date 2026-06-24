package cfl

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func EvalPredicate(action map[string]any, expr string) (bool, error) {
	p := &predParser{tokens: predLex(expr), action: action}
	v, err := p.parseOr()
	if err != nil {
		return false, err
	}
	if p.peek().typ != "eof" {
		return false, fmt.Errorf("unexpected token %q", p.peek().val)
	}
	return truthy(v), nil
}

type predToken struct{ typ, val string }
type predParser struct {
	tokens []predToken
	pos    int
	action map[string]any
}

func predLex(s string) []predToken {
	var out []predToken
	for i := 0; i < len(s); {
		r := rune(s[i])
		if unicode.IsSpace(r) {
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "&&") || strings.HasPrefix(s[i:], "||") || strings.HasPrefix(s[i:], "==") || strings.HasPrefix(s[i:], "!=") || strings.HasPrefix(s[i:], ">=") || strings.HasPrefix(s[i:], "<=") {
			out = append(out, predToken{typ: "op", val: s[i : i+2]})
			i += 2
			continue
		}
		if strings.ContainsRune("()!,<>", r) {
			out = append(out, predToken{typ: string(r), val: string(r)})
			i++
			continue
		}
		if s[i] == '"' || s[i] == '\'' {
			q := s[i]
			j := i + 1
			esc := false
			for ; j < len(s); j++ {
				if esc {
					esc = false
					continue
				}
				if s[j] == '\\' {
					esc = true
					continue
				}
				if s[j] == q {
					break
				}
			}
			lit := s[i:min(j+1, len(s))]
			val, err := strconv.Unquote(lit)
			if err != nil {
				val = strings.Trim(lit, "\"'")
			}
			out = append(out, predToken{typ: "string", val: val})
			i = min(j+1, len(s))
			continue
		}
		if unicode.IsDigit(r) || s[i] == '-' {
			j := i + 1
			for j < len(s) && (unicode.IsDigit(rune(s[j])) || s[j] == '.') {
				j++
			}
			out = append(out, predToken{typ: "number", val: s[i:j]})
			i = j
			continue
		}
		j := i + 1
		for j < len(s) && (unicode.IsLetter(rune(s[j])) || unicode.IsDigit(rune(s[j])) || strings.ContainsRune("._-", rune(s[j]))) {
			j++
		}
		out = append(out, predToken{typ: "ident", val: s[i:j]})
		i = j
	}
	out = append(out, predToken{typ: "eof"})
	return out
}

func (p *predParser) peek() predToken { return p.tokens[p.pos] }
func (p *predParser) take() predToken {
	t := p.peek()
	if p.pos < len(p.tokens)-1 {
		p.pos++
	}
	return t
}
func (p *predParser) match(vals ...string) bool {
	t := p.peek()
	for _, v := range vals {
		if t.val == v || t.typ == v {
			p.take()
			return true
		}
	}
	return false
}

func (p *predParser) parseOr() (any, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.match("||") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = truthy(left) || truthy(right)
	}
	return left, nil
}
func (p *predParser) parseAnd() (any, error) {
	left, err := p.parseCompare()
	if err != nil {
		return nil, err
	}
	for p.match("&&") {
		right, err := p.parseCompare()
		if err != nil {
			return nil, err
		}
		left = truthy(left) && truthy(right)
	}
	return left, nil
}
func (p *predParser) parseCompare() (any, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		op := p.peek().val
		if op != "==" && op != "!=" && op != ">" && op != ">=" && op != "<" && op != "<=" {
			break
		}
		p.take()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		lf, lok := asFloat(left)
		rf, rok := asFloat(right)
		switch op {
		case "==":
			left = fmt.Sprint(left) == fmt.Sprint(right)
		case "!=":
			left = fmt.Sprint(left) != fmt.Sprint(right)
		case ">":
			left = lok && rok && lf > rf
		case ">=":
			left = lok && rok && lf >= rf
		case "<":
			left = lok && rok && lf < rf
		case "<=":
			left = lok && rok && lf <= rf
		}
	}
	return left, nil
}
func (p *predParser) parseUnary() (any, error) {
	if p.match("!") {
		v, err := p.parseUnary()
		return !truthy(v), err
	}
	return p.parsePrimary()
}
func (p *predParser) parsePrimary() (any, error) {
	if p.match("(") {
		v, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		if !p.match(")") {
			return nil, fmt.Errorf("missing )")
		}
		return v, nil
	}
	t := p.take()
	switch t.typ {
	case "string":
		return t.val, nil
	case "number":
		f, err := strconv.ParseFloat(t.val, 64)
		if err != nil {
			return nil, err
		}
		return f, nil
	case "ident":
		if t.val == "true" {
			return true, nil
		}
		if t.val == "false" {
			return false, nil
		}
		path := strings.TrimPrefix(t.val, "action.")
		v, ok := getPath(p.action, path)
		if !ok {
			return nil, nil
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unexpected token %q", t.val)
	}
}
func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case nil:
		return false
	default:
		return true
	}
}
