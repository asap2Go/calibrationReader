package a2l

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// FormulaEnv provides the inputs of a formula evaluation according to
// ASAM MCD-2 MC appendix F (basic and extended formula).
// Vars maps reference names (X, X1, X2, ...) to their values. Scalars are
// slices of length 1. Index selects the element used for element-wise
// evaluation of non-scalar inputs; min()/max() always see the whole slice.
type FormulaEnv struct {
	Vars            map[string][]float64
	Index           int
	SystemConstants map[string]SystemConstant
	depth           int
}

// EvalFormula evaluates an ASAM formula string such as "3*X1/100 + 22.7".
func EvalFormula(formula string, env *FormulaEnv) (float64, error) {
	if env == nil {
		env = &FormulaEnv{}
	}
	if env.depth > 16 {
		return 0, errors.New("formula: system constant recursion too deep")
	}
	formula = strings.TrimSpace(formula)
	if len(formula) >= 2 && formula[0] == '"' && formula[len(formula)-1] == '"' {
		formula = formula[1 : len(formula)-1]
	}
	p := &formulaParser{src: formula, env: env}
	p.next()
	v, err := p.parseLogOr()
	if err != nil {
		return 0, err
	}
	if p.tok.kind != tkEOF {
		return 0, fmt.Errorf("formula %q: unexpected %q at position %d", formula, p.tok.text, p.tok.pos)
	}
	return v, nil
}

type tokKind int

const (
	tkEOF tokKind = iota
	tkNum
	tkIdent
	tkOp
)

type ftoken struct {
	kind tokKind
	text string
	num  float64
	pos  int
}

type formulaParser struct {
	src string
	i   int
	tok ftoken
	env *FormulaEnv
}

var twoCharOps = []string{"<<", ">>", "&&", "||", "<=", ">=", "==", "!="}

func (p *formulaParser) next() {
	for p.i < len(p.src) && unicode.IsSpace(rune(p.src[p.i])) {
		p.i++
	}
	start := p.i
	if p.i >= len(p.src) {
		p.tok = ftoken{kind: tkEOF, pos: start}
		return
	}
	c := p.src[p.i]
	switch {
	case c >= '0' && c <= '9' || c == '.' && p.i+1 < len(p.src) && p.src[p.i+1] >= '0' && p.src[p.i+1] <= '9':
		if c == '0' && p.i+1 < len(p.src) && (p.src[p.i+1] == 'x' || p.src[p.i+1] == 'X') {
			p.i += 2
			for p.i < len(p.src) && strings.ContainsRune("0123456789abcdefABCDEF", rune(p.src[p.i])) {
				p.i++
			}
			v, _ := strconv.ParseUint(p.src[start+2:p.i], 16, 64)
			p.tok = ftoken{kind: tkNum, text: p.src[start:p.i], num: float64(v), pos: start}
			return
		}
		for p.i < len(p.src) && (p.src[p.i] >= '0' && p.src[p.i] <= '9' || p.src[p.i] == '.') {
			p.i++
		}
		if p.i < len(p.src) && (p.src[p.i] == 'e' || p.src[p.i] == 'E') {
			j := p.i + 1
			if j < len(p.src) && (p.src[j] == '+' || p.src[j] == '-') {
				j++
			}
			if j < len(p.src) && p.src[j] >= '0' && p.src[j] <= '9' {
				p.i = j
				for p.i < len(p.src) && p.src[p.i] >= '0' && p.src[p.i] <= '9' {
					p.i++
				}
			}
		}
		v, _ := strconv.ParseFloat(p.src[start:p.i], 64)
		p.tok = ftoken{kind: tkNum, text: p.src[start:p.i], num: v, pos: start}
	case c == '_' || unicode.IsLetter(rune(c)):
		for p.i < len(p.src) && (p.src[p.i] == '_' || p.src[p.i] == '.' || p.src[p.i] == '[' || p.src[p.i] == ']' ||
			unicode.IsLetter(rune(p.src[p.i])) || unicode.IsDigit(rune(p.src[p.i]))) {
			p.i++
		}
		p.tok = ftoken{kind: tkIdent, text: p.src[start:p.i], pos: start}
	default:
		for _, op := range twoCharOps {
			if strings.HasPrefix(p.src[p.i:], op) {
				p.i += 2
				p.tok = ftoken{kind: tkOp, text: op, pos: start}
				return
			}
		}
		p.i++
		p.tok = ftoken{kind: tkOp, text: string(c), pos: start}
	}
}

func (p *formulaParser) isOp(ops ...string) bool {
	if p.tok.kind != tkOp {
		return false
	}
	for _, o := range ops {
		if p.tok.text == o {
			return true
		}
	}
	return false
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func (p *formulaParser) parseLogOr() (float64, error) {
	l, err := p.parseLogAnd()
	for err == nil && p.isOp("||") {
		p.next()
		var r float64
		r, err = p.parseLogAnd()
		l = b2f(l != 0 || r != 0)
	}
	return l, err
}

func (p *formulaParser) parseLogAnd() (float64, error) {
	l, err := p.parseBitOr()
	for err == nil && p.isOp("&&") {
		p.next()
		var r float64
		r, err = p.parseBitOr()
		l = b2f(l != 0 && r != 0)
	}
	return l, err
}

func (p *formulaParser) parseBitOr() (float64, error) {
	l, err := p.parseBitXor()
	for err == nil && p.isOp("|") {
		p.next()
		var r float64
		r, err = p.parseBitXor()
		l = float64(int64(l) | int64(r))
	}
	return l, err
}

func (p *formulaParser) parseBitXor() (float64, error) {
	l, err := p.parseBitAnd()
	for err == nil && p.isOp("^") {
		p.next()
		var r float64
		r, err = p.parseBitAnd()
		l = float64(int64(l) ^ int64(r))
	}
	return l, err
}

func (p *formulaParser) parseBitAnd() (float64, error) {
	l, err := p.parseCompare()
	for err == nil && p.isOp("&") {
		p.next()
		var r float64
		r, err = p.parseCompare()
		l = float64(int64(l) & int64(r))
	}
	return l, err
}

func (p *formulaParser) parseCompare() (float64, error) {
	l, err := p.parseShift()
	for err == nil && p.isOp("<", ">", "<=", ">=", "==", "!=") {
		op := p.tok.text
		p.next()
		var r float64
		r, err = p.parseShift()
		switch op {
		case "<":
			l = b2f(l < r)
		case ">":
			l = b2f(l > r)
		case "<=":
			l = b2f(l <= r)
		case ">=":
			l = b2f(l >= r)
		case "==":
			l = b2f(l == r)
		case "!=":
			l = b2f(l != r)
		}
	}
	return l, err
}

func (p *formulaParser) parseShift() (float64, error) {
	l, err := p.parseAdd()
	for err == nil && p.isOp("<<", ">>") {
		op := p.tok.text
		p.next()
		var r float64
		r, err = p.parseAdd()
		if op == "<<" {
			l = float64(int64(l) << uint64(r))
		} else {
			l = float64(int64(l) >> uint64(r))
		}
	}
	return l, err
}

func (p *formulaParser) parseAdd() (float64, error) {
	l, err := p.parseMul()
	for err == nil && p.isOp("+", "-") {
		op := p.tok.text
		p.next()
		var r float64
		r, err = p.parseMul()
		if op == "+" {
			l += r
		} else {
			l -= r
		}
	}
	return l, err
}

func (p *formulaParser) parseMul() (float64, error) {
	l, err := p.parseUnary()
	for err == nil && p.isOp("*", "/", "%") {
		op := p.tok.text
		p.next()
		var r float64
		r, err = p.parseUnary()
		switch op {
		case "*":
			l *= r
		case "/":
			l /= r
		case "%":
			l = math.Mod(l, r)
		}
	}
	return l, err
}

func (p *formulaParser) parseUnary() (float64, error) {
	if p.isOp("-", "+", "!", "~") {
		op := p.tok.text
		p.next()
		v, err := p.parseUnary()
		switch op {
		case "-":
			return -v, err
		case "!":
			return b2f(v == 0), err
		case "~":
			return float64(^int64(v)), err
		}
		return v, err
	}
	return p.parsePrimary()
}

func (p *formulaParser) expect(op string) error {
	if !p.isOp(op) {
		return fmt.Errorf("formula %q: expected %q at position %d", p.src, op, p.tok.pos)
	}
	p.next()
	return nil
}

func (p *formulaParser) lookupVar(name string) ([]float64, bool) {
	if v, ok := p.env.Vars[name]; ok {
		return v, true
	}
	if name == "X" {
		v, ok := p.env.Vars["X1"]
		return v, ok
	}
	if name == "X1" {
		v, ok := p.env.Vars["X"]
		return v, ok
	}
	return nil, false
}

func (p *formulaParser) element(v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	if len(v) == 1 || p.env.Index >= len(v) {
		return v[0]
	}
	return v[p.env.Index]
}

func (p *formulaParser) parsePrimary() (float64, error) {
	switch p.tok.kind {
	case tkNum:
		v := p.tok.num
		p.next()
		return v, nil
	case tkIdent:
		name := p.tok.text
		p.next()
		if !p.isOp("(") {
			v, ok := p.lookupVar(name)
			if !ok {
				return 0, fmt.Errorf("formula %q: unknown reference %q", p.src, name)
			}
			return p.element(v), nil
		}
		return p.parseCall(strings.ToLower(name))
	case tkOp:
		if p.isOp("(") {
			p.next()
			v, err := p.parseLogOr()
			if err != nil {
				return 0, err
			}
			return v, p.expect(")")
		}
	}
	return 0, fmt.Errorf("formula %q: unexpected %q at position %d", p.src, p.tok.text, p.tok.pos)
}

func (p *formulaParser) parseCall(fn string) (float64, error) {
	p.next() // consume '('
	switch fn {
	case "sysc":
		// the argument is the raw identifier of a SYSTEM_CONSTANT
		end := strings.IndexByte(p.src[p.tok.pos:], ')')
		if end < 0 {
			return 0, fmt.Errorf("formula %q: unterminated sysc()", p.src)
		}
		name := strings.TrimSpace(p.src[p.tok.pos : p.tok.pos+end])
		p.i = p.tok.pos + end
		p.next()
		if err := p.expect(")"); err != nil {
			return 0, err
		}
		sc, ok := p.env.SystemConstants[name]
		if !ok {
			// the parser keeps the quotes of the SYSTEM_CONSTANT name
			sc, ok = p.env.SystemConstants["\""+name+"\""]
		}
		if !ok {
			return 0, fmt.Errorf("formula: unknown system constant %q", name)
		}
		val := strings.Trim(sc.Value, "\"")
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f, nil
		}
		sub := *p.env
		sub.depth++
		return EvalFormula(val, &sub)
	case "min", "max":
		if p.tok.kind != tkIdent {
			return 0, fmt.Errorf("formula %q: %s() expects a reference", p.src, fn)
		}
		v, ok := p.lookupVar(p.tok.text)
		if !ok || len(v) == 0 {
			return 0, fmt.Errorf("formula %q: unknown reference %q", p.src, p.tok.text)
		}
		p.next()
		if err := p.expect(")"); err != nil {
			return 0, err
		}
		r := v[0]
		for _, x := range v[1:] {
			if fn == "min" {
				r = math.Min(r, x)
			} else {
				r = math.Max(r, x)
			}
		}
		return r, nil
	}
	var args []float64
	if !p.isOp(")") {
		for {
			v, err := p.parseLogOr()
			if err != nil {
				return 0, err
			}
			args = append(args, v)
			if !p.isOp(",") {
				break
			}
			p.next()
		}
	}
	if err := p.expect(")"); err != nil {
		return 0, err
	}
	one := func(f func(float64) float64) (float64, error) {
		if len(args) != 1 {
			return 0, fmt.Errorf("formula %q: %s() expects 1 argument", p.src, fn)
		}
		return f(args[0]), nil
	}
	switch fn {
	case "sin":
		return one(math.Sin)
	case "cos":
		return one(math.Cos)
	case "tan":
		return one(math.Tan)
	case "asin":
		return one(math.Asin)
	case "acos":
		return one(math.Acos)
	case "atan":
		return one(math.Atan)
	case "sinh":
		return one(math.Sinh)
	case "cosh":
		return one(math.Cosh)
	case "tanh":
		return one(math.Tanh)
	case "exp":
		return one(math.Exp)
	case "log":
		return one(math.Log)
	case "log10":
		return one(math.Log10)
	case "sqrt":
		return one(math.Sqrt)
	case "abs":
		return one(math.Abs)
	case "hex", "phy":
		return one(func(x float64) float64 { return x })
	case "pow":
		if len(args) != 2 {
			return 0, fmt.Errorf("formula %q: pow() expects 2 arguments", p.src)
		}
		return math.Pow(args[0], args[1]), nil
	}
	return 0, fmt.Errorf("formula %q: unsupported function %s()", p.src, fn)
}
