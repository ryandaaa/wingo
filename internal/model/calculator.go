package model

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

type calculation struct {
	Value   float64
	Percent bool
}
type mathParser struct {
	s        []rune
	i, depth int
	degrees  bool
}

func NormalizeMath(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		switch r {
		case '×', '＊':
			return '*'
		case '÷', '／':
			return '/'
		case '−', '－':
			return '-'
		case '＋':
			return '+'
		case '（':
			return '('
		case '）':
			return ')'
		case '，', ',', '．', '。':
			return '.'
		case '％':
			return '%'
		case '＾':
			return '^'
		}
		if r >= '０' && r <= '９' {
			return '0' + r - '０'
		}
		return unicode.ToLower(r)
	}, s)
}
func Calculate(s string, degrees bool) (float64, error) {
	r := []rune(NormalizeMath(s))
	if len(r) == 0 || len(r) > 512 {
		return 0, fmt.Errorf("enter an expression of up to 512 characters")
	}
	p := mathParser{s: r, degrees: degrees}
	v, err := p.sum()
	if err != nil {
		return 0, err
	}
	if p.i != len(r) {
		return 0, fmt.Errorf("unexpected input")
	}
	if math.IsNaN(v.Value) || math.IsInf(v.Value, 0) {
		return 0, fmt.Errorf("result is not finite")
	}
	return v.Value, nil
}
func FormatCalculation(v float64) string {
	if math.Abs(v) < 1e-13 {
		v = 0
	}
	return strconv.FormatFloat(v, 'g', 13, 64)
}
func SearchCalculation(s string) (string, bool) {
	t := NormalizeMath(s)
	if len(t) < 3 || !strings.ContainsAny(t, "+-*/%^") {
		return "", false
	}
	// Search should not steal a file or app query. Only arithmetic, numbers and parentheses.
	for _, r := range t {
		if !strings.ContainsRune("0123456789.+-*/%^()e", r) {
			return "", false
		}
	}
	n, e := Calculate(t, true)
	return FormatCalculation(n), e == nil
}
func (p *mathParser) peek() rune {
	if p.i >= len(p.s) {
		return 0
	}
	return p.s[p.i]
}
func (p *mathParser) eat(r rune) bool {
	if p.peek() == r {
		p.i++
		return true
	}
	return false
}
func (p *mathParser) sum() (calculation, error) {
	n, e := p.product()
	if e != nil {
		return n, e
	}
	for p.peek() == '+' || p.peek() == '-' {
		op := p.peek()
		p.i++
		r, err := p.product()
		if err != nil {
			return n, err
		}
		v := r.Value
		if r.Percent {
			v *= n.Value
		}
		if op == '+' {
			n.Value += v
		} else {
			n.Value -= v
		}
		n.Percent = false
	}
	return n, nil
}
func startsFactor(r rune) bool {
	return r == '(' || r == '√' || r == 'π' || r == 'e' || unicode.IsLetter(r) || r >= '0' && r <= '9' || r == '.'
}
func (p *mathParser) product() (calculation, error) {
	n, e := p.unary()
	if e != nil {
		return n, e
	}
	for {
		op := p.peek()
		implicit := false
		if op != '*' && op != '/' && op != '%' && op != 'x' {
			if op == '(' || op == '√' || op == 'π' || unicode.IsLetter(op) {
				op = '*'
				implicit = true
			} else {
				break
			}
		}
		if !implicit {
			p.i++
		}
		v, e := p.unary()
		if e != nil {
			return n, e
		}
		switch op {
		case '*', 'x':
			n.Value *= v.Value
		case '/':
			if v.Value == 0 {
				return n, fmt.Errorf("division by zero")
			}
			n.Value /= v.Value
		case '%':
			if v.Value == 0 {
				return n, fmt.Errorf("division by zero")
			}
			n.Value = math.Mod(n.Value, v.Value)
		}
		n.Percent = false
	}
	return n, nil
}
func (p *mathParser) unary() (calculation, error) {
	p.depth++
	defer func() { p.depth-- }()
	if p.depth > 64 {
		return calculation{}, fmt.Errorf("expression is too deeply nested")
	}
	if p.eat('+') {
		return p.unary()
	}
	if p.eat('-') {
		v, e := p.unary()
		v.Value = -v.Value
		return v, e
	}
	n, e := p.postfix()
	if e != nil {
		return n, e
	}
	if p.eat('^') {
		v, e := p.unary()
		if e != nil {
			return n, e
		}
		n = calculation{Value: math.Pow(n.Value, v.Value)}
	}
	return n, nil
}
func (p *mathParser) postfix() (calculation, error) {
	n, e := p.atom()
	if e != nil {
		return n, e
	}
	for {
		if p.peek() == '%' && (p.i+1 == len(p.s) || !startsFactor(p.s[p.i+1])) {
			p.i++
			n.Value /= 100
			n.Percent = true
			continue
		}
		if p.eat('!') {
			if n.Value < 0 || n.Value > 170 || n.Value != math.Trunc(n.Value) {
				return n, fmt.Errorf("factorial requires an integer from 0 to 170")
			}
			v := 1.
			for i := 2.; i <= n.Value; i++ {
				v *= i
			}
			n = calculation{Value: v}
			continue
		}
		break
	}
	return n, nil
}
func (p *mathParser) atom() (calculation, error) {
	if p.eat('(') {
		n, e := p.sum()
		if e != nil {
			return n, e
		}
		if !p.eat(')') && p.peek() != 0 {
			return n, fmt.Errorf("missing closing parenthesis")
		}
		return n, nil
	}
	if p.eat('π') {
		return calculation{Value: math.Pi}, nil
	}
	if p.eat('√') {
		n, e := p.unary()
		return calculation{Value: math.Sqrt(n.Value)}, e
	}
	if unicode.IsLetter(p.peek()) {
		start := p.i
		for unicode.IsLetter(p.peek()) {
			p.i++
		}
		name := string(p.s[start:p.i])
		if name == "pi" {
			return calculation{Value: math.Pi}, nil
		}
		if name == "e" {
			return calculation{Value: math.E}, nil
		}
		if !p.eat('(') {
			return calculation{}, fmt.Errorf("function requires parentheses")
		}
		n, e := p.sum()
		if e != nil {
			return n, e
		}
		if !p.eat(')') && p.peek() != 0 {
			return n, fmt.Errorf("missing closing parenthesis")
		}
		x := n.Value
		angle := x
		if p.degrees {
			angle = x * math.Pi / 180
		}
		v := 0.
		switch name {
		case "sqrt":
			v = math.Sqrt(x)
		case "abs":
			v = math.Abs(x)
		case "log":
			v = math.Log10(x)
		case "ln":
			v = math.Log(x)
		case "exp":
			v = math.Exp(x)
		case "sin":
			v = math.Sin(angle)
		case "cos":
			v = math.Cos(angle)
		case "tan":
			v = math.Tan(angle)
		case "asin":
			v = math.Asin(x)
			if p.degrees {
				v *= 180 / math.Pi
			}
		case "acos":
			v = math.Acos(x)
			if p.degrees {
				v *= 180 / math.Pi
			}
		case "atan":
			v = math.Atan(x)
			if p.degrees {
				v *= 180 / math.Pi
			}
		default:
			return n, fmt.Errorf("unknown function: %s", name)
		}
		return calculation{Value: v}, nil
	}
	start := p.i
	for r := p.peek(); r >= '0' && r <= '9' || r == '.'; r = p.peek() {
		p.i++
	}
	if p.i == start {
		return calculation{}, fmt.Errorf("expected a number")
	}
	// Scientific notation is accepted only with an actual exponent.
	if p.peek() == 'e' && p.i+1 < len(p.s) {
		save := p.i
		p.i++
		if p.peek() == '+' || p.peek() == '-' {
			p.i++
		}
		begin := p.i
		for p.peek() >= '0' && p.peek() <= '9' {
			p.i++
		}
		if begin == p.i {
			p.i = save
		}
	}
	v, e := strconv.ParseFloat(string(p.s[start:p.i]), 64)
	if e != nil {
		return calculation{}, fmt.Errorf("invalid number")
	}
	return calculation{Value: v}, nil
}

type Calculation struct{ Expression, Result string }

func (s *State) CalcValue() (float64, error) {
	if s.CalcInput == "" {
		return 0, nil
	}
	if s.CalcEvaluated && s.CalcResult != "" {
		return strconv.ParseFloat(s.CalcResult, 64)
	}
	return Calculate(s.CalcInput, !s.CalcRadians)
}
func (s *State) CalcKey(key string) {
	if s.ProgrammerKey(key) || s.CalcUnitKey(key) {
		return
	}

	if s.Focus != "calc" {
		s.SetFocus("calc")
	}
	switch key {
	case "mode:standard":
		s.CalcScientific = false
		s.CalcConverter = false
		s.CalcProgrammer = false
		s.SetFocus("calc")
		return
	case "mode:scientific":
		s.CalcScientific = true
		s.CalcConverter = false
		s.CalcProgrammer = false
		s.SetFocus("calc")
		return
	case "mode:converter":
		s.CalcProgrammer = false
		s.CalcConverter = true
		s.EnsureCalcUnits()
		s.SetFocus("calc-unit")
		return
	case "mode:programmer":
		s.CalcConverter = false
		s.CalcProgrammer = true
		s.EnsureProgrammer()
		s.SetFocus("calc-programmer")
		return
	case "history":
		s.CalcHideHistory = !s.CalcHideHistory
		return
	case "clearhistory":
		s.CalcHistory = nil
		s.CalcHistoryScroll = 0
		return
	case "deg", "angle":
		s.CalcRadians = !s.CalcRadians
		s.CalcError = ""
		s.CalcResult = ""
		s.CalcEvaluated = false
		return
	case "mc":
		s.CalcMemory = 0
		s.CalcHasMemory = false
		return
	case "mr":
		if !s.CalcHasMemory {
			return
		}
		if s.CalcEvaluated {
			s.CalcInput = ""
			s.SetFocus("calc")
		}
		s.ReplaceText(FormatCalculation(s.CalcMemory))
		return
	case "ms", "m+", "m-":
		value, err := s.CalcValue()
		if err != nil {
			s.CalcError = err.Error()
			return
		}
		if key == "ms" {
			s.CalcMemory = value
		} else if key == "m+" {
			s.CalcMemory += value
		} else {
			s.CalcMemory -= value
		}
		if math.IsNaN(s.CalcMemory) || math.IsInf(s.CalcMemory, 0) {
			s.CalcMemory = 0
			s.CalcHasMemory = false
			s.CalcError = "Memory overflow"
			return
		}
		s.CalcHasMemory = true
		return
	case "C", "ac":
		s.CalcInput = ""
		s.CalcError = ""
		s.CalcResult = ""
		s.CalcEvaluated = false
		s.Edit = Edit{}
		return
	case "back":
		s.CalcEvaluated = false
		s.CalcResult = ""
		s.Erase()
		return
	case "=":
		s.EvaluateCalc()
		return
	}
	if v, ok := strings.CutPrefix(key, "reuse:"); ok {
		i, err := strconv.Atoi(v)
		if err == nil && i >= 0 && i < len(s.CalcHistory) {
			s.CalcInput = s.CalcHistory[i].Result
			s.CalcResult = ""
			s.CalcError = ""
			s.CalcEvaluated = false
			s.SetFocus("calc")
		}
		return
	}
	if s.CalcEvaluated {
		val := s.CalcResult
		if strings.Contains("+-*/^%", key) && len(key) == 1 || key == "percent" || key == "±" || key == "square" || key == "sin" || key == "cos" || key == "tan" || key == "log" || key == "ln" || key == "exp" {
			s.CalcInput = val
		} else {
			s.CalcInput = ""
		}
		s.CalcEvaluated = false
		s.CalcResult = ""
		s.SetFocus("calc")
	}
	switch key {
	case "±":
		if s.CalcInput != "" {
			s.CalcInput = "-(" + s.CalcInput + ")"
			s.SetFocus("calc")
		}
	case "percent":
		s.ReplaceText("%")
	case "square":
		if s.CalcInput != "" {
			s.CalcInput = "(" + s.CalcInput + ")^2"
			s.SetFocus("calc")
		}
	case "sin", "cos", "tan", "log", "ln", "exp":
		if s.CalcInput != "" {
			s.CalcInput = key + "(" + s.CalcInput + ")"
			s.SetFocus("calc")
		} else {
			s.ReplaceText(key + "(")
		}
	case "pi":
		s.ReplaceText("π")
	default:
		s.ReplaceText(key)
	}
}
func (s *State) EvaluateCalc() {
	if strings.TrimSpace(s.CalcInput) == "" || (s.CalcEvaluated && s.CalcResult != "") {
		return
	}
	v, e := Calculate(s.CalcInput, !s.CalcRadians)
	if e != nil {
		s.CalcError = e.Error()
		return
	}
	s.CalcResult = FormatCalculation(v)
	s.CalcEvaluated = true
	s.CalcError = ""
	s.CalcHistory = append([]Calculation{{s.CalcInput, s.CalcResult}}, s.CalcHistory...)
	if len(s.CalcHistory) > 30 {
		s.CalcHistory = s.CalcHistory[:30]
	}
}
