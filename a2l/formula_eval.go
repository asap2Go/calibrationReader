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
// Formulas that are evaluated repeatedly should be compiled once with
// CompileFormula instead.
func EvalFormula(formula string, env *FormulaEnv) (float64, error) {
	if env == nil {
		env = &FormulaEnv{}
	}
	f, err := compileFormula(formula, env.SystemConstants, env.depth)
	if err != nil {
		return 0, err
	}
	return f.Eval(env)
}

// CompiledFormula is a compiled ASAM formula. It is immutable and may be
// evaluated concurrently.
type CompiledFormula struct {
	src  string
	root fexpr
}

// fctx is the evaluation context: either an environment or, on the fast
// path, the single input value X / X1 of a conversion formula.
type fctx struct {
	env *FormulaEnv
	x   float64
}

type fexpr func(c *fctx) (float64, error)

// CompileFormula parses formula once. References to SYSTEM_CONSTANTs (sysc)
// are resolved now; references to inputs (X, X1, X2, ...) at evaluation.
func CompileFormula(formula string, systemConstants map[string]SystemConstant) (*CompiledFormula, error) {
	return compileFormula(formula, systemConstants, 0)
}

func compileFormula(formula string, sysc map[string]SystemConstant, depth int) (*CompiledFormula, error) {
	if depth > 16 {
		return nil, errors.New("formula: system constant recursion too deep")
	}
	formula = strings.TrimSpace(formula)
	if len(formula) >= 2 && formula[0] == '"' && formula[len(formula)-1] == '"' {
		formula = formula[1 : len(formula)-1]
	}
	p := &formulaParser{src: formula, sysc: sysc, depth: depth}
	p.next()
	root, err := p.parseLogOr()
	if err != nil {
		return nil, err
	}
	if p.tok.kind != tkEOF {
		return nil, fmt.Errorf("formula %q: unexpected %q at position %d", formula, p.tok.text, p.tok.pos)
	}
	return &CompiledFormula{src: formula, root: root}, nil
}

// String returns the formula text.
func (f *CompiledFormula) String() string {
	return f.src
}

// Eval evaluates the formula with the inputs of env.
func (f *CompiledFormula) Eval(env *FormulaEnv) (float64, error) {
	if env == nil {
		env = &FormulaEnv{}
	}
	return f.root(&fctx{env: env})
}

// EvalX evaluates a conversion formula for the single input X (= X1)
// without building an environment.
func (f *CompiledFormula) EvalX(x float64) (float64, error) {
	return f.root(&fctx{x: x})
}

func constExpr(v float64) fexpr {
	return func(*fctx) (float64, error) { return v, nil }
}

// binaryExpr combines two sub-expressions; errors of the left side win.
func binaryExpr(l, r fexpr, op func(a, b float64) float64) fexpr {
	return func(c *fctx) (float64, error) {
		a, err := l(c)
		if err != nil {
			return 0, err
		}
		b, err := r(c)
		if err != nil {
			return 0, err
		}
		return op(a, b), nil
	}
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
	src   string
	i     int
	tok   ftoken
	sysc  map[string]SystemConstant
	depth int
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

func (p *formulaParser) parseLogOr() (fexpr, error) {
	l, err := p.parseLogAnd()
	for err == nil && p.isOp("||") {
		p.next()
		var r fexpr
		if r, err = p.parseLogAnd(); err == nil {
			l = binaryExpr(l, r, func(a, b float64) float64 { return b2f(a != 0 || b != 0) })
		}
	}
	return l, err
}

func (p *formulaParser) parseLogAnd() (fexpr, error) {
	l, err := p.parseBitOr()
	for err == nil && p.isOp("&&") {
		p.next()
		var r fexpr
		if r, err = p.parseBitOr(); err == nil {
			l = binaryExpr(l, r, func(a, b float64) float64 { return b2f(a != 0 && b != 0) })
		}
	}
	return l, err
}

func (p *formulaParser) parseBitOr() (fexpr, error) {
	l, err := p.parseBitXor()
	for err == nil && p.isOp("|") {
		p.next()
		var r fexpr
		if r, err = p.parseBitXor(); err == nil {
			l = binaryExpr(l, r, func(a, b float64) float64 { return float64(int64(a) | int64(b)) })
		}
	}
	return l, err
}

func (p *formulaParser) parseBitXor() (fexpr, error) {
	l, err := p.parseBitAnd()
	for err == nil && p.isOp("^") {
		p.next()
		var r fexpr
		if r, err = p.parseBitAnd(); err == nil {
			l = binaryExpr(l, r, func(a, b float64) float64 { return float64(int64(a) ^ int64(b)) })
		}
	}
	return l, err
}

func (p *formulaParser) parseBitAnd() (fexpr, error) {
	l, err := p.parseCompare()
	for err == nil && p.isOp("&") {
		p.next()
		var r fexpr
		if r, err = p.parseCompare(); err == nil {
			l = binaryExpr(l, r, func(a, b float64) float64 { return float64(int64(a) & int64(b)) })
		}
	}
	return l, err
}

func (p *formulaParser) parseCompare() (fexpr, error) {
	l, err := p.parseShift()
	for err == nil && p.isOp("<", ">", "<=", ">=", "==", "!=") {
		op := p.tok.text
		p.next()
		var r fexpr
		if r, err = p.parseShift(); err != nil {
			break
		}
		var f func(a, b float64) float64
		switch op {
		case "<":
			f = func(a, b float64) float64 { return b2f(a < b) }
		case ">":
			f = func(a, b float64) float64 { return b2f(a > b) }
		case "<=":
			f = func(a, b float64) float64 { return b2f(a <= b) }
		case ">=":
			f = func(a, b float64) float64 { return b2f(a >= b) }
		case "==":
			f = func(a, b float64) float64 { return b2f(a == b) }
		default:
			f = func(a, b float64) float64 { return b2f(a != b) }
		}
		l = binaryExpr(l, r, f)
	}
	return l, err
}

func (p *formulaParser) parseShift() (fexpr, error) {
	l, err := p.parseAdd()
	for err == nil && p.isOp("<<", ">>") {
		op := p.tok.text
		p.next()
		var r fexpr
		if r, err = p.parseAdd(); err != nil {
			break
		}
		if op == "<<" {
			l = binaryExpr(l, r, func(a, b float64) float64 { return float64(int64(a) << uint64(b)) })
		} else {
			l = binaryExpr(l, r, func(a, b float64) float64 { return float64(int64(a) >> uint64(b)) })
		}
	}
	return l, err
}

func (p *formulaParser) parseAdd() (fexpr, error) {
	l, err := p.parseMul()
	for err == nil && p.isOp("+", "-") {
		op := p.tok.text
		p.next()
		var r fexpr
		if r, err = p.parseMul(); err != nil {
			break
		}
		if op == "+" {
			l = binaryExpr(l, r, func(a, b float64) float64 { return a + b })
		} else {
			l = binaryExpr(l, r, func(a, b float64) float64 { return a - b })
		}
	}
	return l, err
}

func (p *formulaParser) parseMul() (fexpr, error) {
	l, err := p.parseUnary()
	for err == nil && p.isOp("*", "/", "%") {
		op := p.tok.text
		p.next()
		var r fexpr
		if r, err = p.parseUnary(); err != nil {
			break
		}
		switch op {
		case "*":
			l = binaryExpr(l, r, func(a, b float64) float64 { return a * b })
		case "/":
			l = binaryExpr(l, r, func(a, b float64) float64 { return a / b })
		default:
			l = binaryExpr(l, r, math.Mod)
		}
	}
	return l, err
}

func (p *formulaParser) parseUnary() (fexpr, error) {
	if p.isOp("-", "+", "!", "~") {
		op := p.tok.text
		p.next()
		v, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		var f func(float64) float64
		switch op {
		case "-":
			f = func(a float64) float64 { return -a }
		case "!":
			f = func(a float64) float64 { return b2f(a == 0) }
		case "~":
			f = func(a float64) float64 { return float64(^int64(a)) }
		default:
			return v, nil
		}
		return func(c *fctx) (float64, error) {
			a, err := v(c)
			return f(a), err
		}, nil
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

func lookupVar(env *FormulaEnv, name string) ([]float64, bool) {
	if v, ok := env.Vars[name]; ok {
		return v, true
	}
	if name == "X" {
		v, ok := env.Vars["X1"]
		return v, ok
	}
	if name == "X1" {
		v, ok := env.Vars["X"]
		return v, ok
	}
	return nil, false
}

// variable returns the values of a reference; on the fast path only X and X1 exist.
func variable(c *fctx, name, src string) ([]float64, error) {
	if c.env == nil {
		if name == "X" || name == "X1" {
			return []float64{c.x}, nil
		}
	} else if v, ok := lookupVar(c.env, name); ok {
		return v, nil
	}
	return nil, fmt.Errorf("formula %q: unknown reference %q", src, name)
}

func element(env *FormulaEnv, v []float64) float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	if len(v) == 1 || env == nil || env.Index >= len(v) {
		return v[0]
	}
	return v[env.Index]
}

func (p *formulaParser) parsePrimary() (fexpr, error) {
	switch p.tok.kind {
	case tkNum:
		v := p.tok.num
		p.next()
		return constExpr(v), nil
	case tkIdent:
		name := p.tok.text
		p.next()
		if !p.isOp("(") {
			src := p.src
			if name == "X" || name == "X1" {
				return func(c *fctx) (float64, error) {
					if c.env == nil {
						return c.x, nil
					}
					v, err := variable(c, name, src)
					if err != nil {
						return 0, err
					}
					return element(c.env, v), nil
				}, nil
			}
			return func(c *fctx) (float64, error) {
				v, err := variable(c, name, src)
				if err != nil {
					return 0, err
				}
				return element(c.env, v), nil
			}, nil
		}
		return p.parseCall(strings.ToLower(name))
	case tkOp:
		if p.isOp("(") {
			p.next()
			v, err := p.parseLogOr()
			if err != nil {
				return nil, err
			}
			return v, p.expect(")")
		}
	}
	return nil, fmt.Errorf("formula %q: unexpected %q at position %d", p.src, p.tok.text, p.tok.pos)
}

func (p *formulaParser) parseCall(fn string) (fexpr, error) {
	p.next() // consume '('
	switch fn {
	case "sysc":
		// the argument is the raw identifier of a SYSTEM_CONSTANT
		end := strings.IndexByte(p.src[p.tok.pos:], ')')
		if end < 0 {
			return nil, fmt.Errorf("formula %q: unterminated sysc()", p.src)
		}
		name := strings.TrimSpace(p.src[p.tok.pos : p.tok.pos+end])
		p.i = p.tok.pos + end
		p.next()
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		sc, ok := p.sysc[name]
		if !ok {
			// the parser keeps the quotes of the SYSTEM_CONSTANT name
			sc, ok = p.sysc["\""+name+"\""]
		}
		if !ok {
			return nil, fmt.Errorf("formula: unknown system constant %q", name)
		}
		val := strings.Trim(sc.Value, "\"")
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return constExpr(f), nil
		}
		sub, err := compileFormula(val, p.sysc, p.depth+1)
		if err != nil {
			return nil, err
		}
		return sub.root, nil
	case "interp":
		// interp(x, a [,b [,c [,d [,e]]]]) of DEPENDENT_CHARACTERISTIC formulas
		// (appendix G): the value of curve/map x interpolated at the axis
		// positions. Positions may be written without decimal point. The
		// formula is accepted here; evaluating it needs the axes of x, which
		// the reader does not do: dependent values are read from memory.
		if p.tok.kind != tkIdent {
			return nil, fmt.Errorf("formula %q: interp() expects a reference", p.src)
		}
		src := p.src
		p.next()
		n := 0
		for p.tok.kind == tkOp && p.tok.text == "," {
			p.next()
			if _, err := p.parseLogOr(); err != nil {
				return nil, err
			}
			n++
		}
		if n < 1 || n > 5 {
			return nil, fmt.Errorf("formula %q: interp() expects 1 to 5 axis positions", src)
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return func(*fctx) (float64, error) {
			return 0, fmt.Errorf("formula %q: interp() is not evaluated", src)
		}, nil
	case "min", "max":
		if p.tok.kind != tkIdent {
			return nil, fmt.Errorf("formula %q: %s() expects a reference", p.src, fn)
		}
		name, src, isMin := p.tok.text, p.src, fn == "min"
		p.next()
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return func(c *fctx) (float64, error) {
			v, err := variable(c, name, src)
			if err != nil || len(v) == 0 {
				return 0, fmt.Errorf("formula %q: unknown reference %q", src, name)
			}
			r := v[0]
			for _, x := range v[1:] {
				if isMin {
					r = math.Min(r, x)
				} else {
					r = math.Max(r, x)
				}
			}
			return r, nil
		}, nil
	}
	var args []fexpr
	if !p.isOp(")") {
		for {
			v, err := p.parseLogOr()
			if err != nil {
				return nil, err
			}
			args = append(args, v)
			if !p.isOp(",") {
				break
			}
			p.next()
		}
	}
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	one := func(f func(float64) float64) (fexpr, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("formula %q: %s() expects 1 argument", p.src, fn)
		}
		a := args[0]
		return func(c *fctx) (float64, error) {
			v, err := a(c)
			return f(v), err
		}, nil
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
			return nil, fmt.Errorf("formula %q: pow() expects 2 arguments", p.src)
		}
		return binaryExpr(args[0], args[1], math.Pow), nil
	}
	return nil, fmt.Errorf("formula %q: unsupported function %s()", p.src, fn)
}
