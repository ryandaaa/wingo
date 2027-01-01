package model

import (
	"errors"
	"strconv"
	"strings"
)

type bitParser struct {
	s                    []byte
	i, depth, base, bits int
	mask                 uint64
}

func validProgrammerBase(base int) bool { return base == 2 || base == 8 || base == 10 || base == 16 }
func programmerMask(bits int) (uint64, bool) {
	switch bits {
	case 8, 16, 32:
		return (uint64(1) << bits) - 1, true
	case 64:
		return ^uint64(0), true
	}
	return 0, false
}
func ProgrammerEvaluate(expression string, base, bits int) (uint64, error) {
	mask, ok := programmerMask(bits)
	if !ok || !validProgrammerBase(base) {
		return 0, errors.New("Choose a base and word size")
	}
	text := NormalizeMath(expression)
	text = strings.NewReplacer("xor", "^", "and", "&", "or", "|", "not", "~", "mod", "%").Replace(text)
	if len(text) == 0 || len(text) > 512 {
		return 0, errors.New("Enter an integer expression")
	}
	p := bitParser{s: []byte(text), base: base, bits: bits, mask: mask}
	v, e := p.or()
	if e != nil {
		return 0, e
	}
	if p.i != len(p.s) {
		return 0, errors.New("Unexpected input for this base")
	}
	return v, nil
}
func (p *bitParser) eat(v string) bool {
	if strings.HasPrefix(string(p.s[p.i:]), v) {
		p.i += len(v)
		return true
	}
	return false
}
func (p *bitParser) or() (uint64, error) {
	a, e := p.xor()
	if e != nil {
		return 0, e
	}
	for p.eat("|") {
		b, e := p.xor()
		if e != nil {
			return 0, e
		}
		a = (a | b) & p.mask
	}
	return a, nil
}
func (p *bitParser) xor() (uint64, error) {
	a, e := p.and()
	if e != nil {
		return 0, e
	}
	for p.eat("^") {
		b, e := p.and()
		if e != nil {
			return 0, e
		}
		a = (a ^ b) & p.mask
	}
	return a, nil
}
func (p *bitParser) and() (uint64, error) {
	a, e := p.shift()
	if e != nil {
		return 0, e
	}
	for p.eat("&") {
		b, e := p.shift()
		if e != nil {
			return 0, e
		}
		a = (a & b) & p.mask
	}
	return a, nil
}
func (p *bitParser) shift() (uint64, error) {
	a, e := p.sum()
	if e != nil {
		return 0, e
	}
	for {
		left := p.eat("<<")
		if !left && !p.eat(">>") {
			return a, nil
		}
		b, e := p.sum()
		if e != nil {
			return 0, e
		}
		if b >= uint64(p.bits) {
			return 0, errors.New("Shift count exceeds word size")
		}
		if left {
			a = (a << b) & p.mask
		} else {
			a >>= b
		}
	}
}
func (p *bitParser) sum() (uint64, error) {
	a, e := p.product()
	if e != nil {
		return 0, e
	}
	for {
		add := p.eat("+")
		if !add && !p.eat("-") {
			return a, nil
		}
		b, e := p.product()
		if e != nil {
			return 0, e
		}
		if add {
			a = (a + b) & p.mask
		} else {
			a = (a - b) & p.mask
		}
	}
}
func (p *bitParser) product() (uint64, error) {
	a, e := p.unary()
	if e != nil {
		return 0, e
	}
	for {
		mul := p.eat("*")
		div := false
		if !mul {
			div = p.eat("/")
		}
		if !mul && !div && !p.eat("%") {
			return a, nil
		}
		b, e := p.unary()
		if e != nil {
			return 0, e
		}
		if mul {
			a = (a * b) & p.mask
			continue
		}
		if b == 0 {
			return 0, errors.New("Cannot divide by zero")
		}
		if div {
			a /= b
		} else {
			a %= b
		}
	}
}
func (p *bitParser) unary() (uint64, error) {
	if p.depth >= 64 {
		return 0, errors.New("Expression is too deeply nested")
	}
	p.depth++
	defer func() { p.depth-- }()
	if p.eat("~") {
		v, e := p.unary()
		return (^v) & p.mask, e
	}
	if p.eat("-") {
		v, e := p.unary()
		return (-v) & p.mask, e
	}
	if p.eat("+") {
		return p.unary()
	}
	if p.eat("(") {
		v, e := p.or()
		if e != nil {
			return 0, e
		}
		if !p.eat(")") {
			return 0, errors.New("Missing closing parenthesis")
		}
		return v, nil
	}
	return p.number()
}
func programmerDigit(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int(c-'a') + 10
	}
	return -1
}
func (p *bitParser) number() (uint64, error) {
	base := p.base
	if p.i+2 < len(p.s) && p.s[p.i] == '0' {
		candidate := 0
		switch p.s[p.i+1] {
		case 'x':
			candidate = 16
		case 'b':
			candidate = 2
		case 'o':
			candidate = 8
		case 'd':
			candidate = 10
		}
		if candidate != 0 && programmerDigit(p.s[p.i+2]) >= 0 && programmerDigit(p.s[p.i+2]) < candidate {
			base = candidate
			p.i += 2
		}
	}
	start := p.i
	for p.i < len(p.s) {
		d := programmerDigit(p.s[p.i])
		if d < 0 || d >= base {
			break
		}
		p.i++
	}
	if p.i == start {
		return 0, errors.New("Invalid integer for selected base")
	}
	v, e := strconv.ParseUint(string(p.s[start:p.i]), base, 64)
	if e != nil || v > p.mask {
		return 0, errors.New("Integer does not fit word size")
	}
	return v, nil
}
func FormatProgrammer(value uint64, base int) string {
	if !validProgrammerBase(base) {
		return ""
	}
	return strings.ToUpper(strconv.FormatUint(value, base))
}

type ProgrammerState struct {
	Initialized bool
	Base, Bits  int
	Input       string
}

func (s *State) EnsureProgrammer() {
	if !s.CalcProg.Initialized {
		s.CalcProg = ProgrammerState{Initialized: true, Base: 10, Bits: 64, Input: "0"}
	}
}
func (s *State) ProgrammerValue() (uint64, error) {
	return ProgrammerEvaluate(s.CalcProg.Input, s.CalcProg.Base, s.CalcProg.Bits)
}
func (s *State) ProgrammerResult() (string, error) {
	v, e := s.ProgrammerValue()
	if e != nil {
		return "", e
	}
	return FormatProgrammer(v, s.CalcProg.Base), nil
}
func (s *State) ProgrammerKey(key string) bool {
	if !strings.HasPrefix(key, "prog:") {
		return false
	}
	if !s.CalcProgrammer {
		return true
	}
	s.EnsureProgrammer()
	p := &s.CalcProg
	if k, ok := strings.CutPrefix(key, "prog:base:"); ok {
		base, e := strconv.Atoi(k)
		if e != nil || !validProgrammerBase(base) || base == p.Base {
			return true
		}
		if strings.TrimSpace(p.Input) != "" {
			v, e := s.ProgrammerValue()
			if e != nil {
				s.Status = "Finish the expression before changing base"
				return true
			}
			p.Input = FormatProgrammer(v, base)
		}
		p.Base = base
		s.SetFocus("calc-programmer")
		return true
	}
	if k, ok := strings.CutPrefix(key, "prog:bits:"); ok {
		bits, e := strconv.Atoi(k)
		mask, valid := programmerMask(bits)
		if e != nil || !valid || bits == p.Bits {
			return true
		}
		if strings.TrimSpace(p.Input) != "" {
			v, e := s.ProgrammerValue()
			if e != nil || v > mask {
				s.Status = "Value does not fit the selected word size"
				return true
			}
			p.Input = FormatProgrammer(v, p.Base)
		}
		p.Bits = bits
		s.SetFocus("calc-programmer")
		return true
	}
	if k, ok := strings.CutPrefix(key, "prog:key:"); ok {
		if s.Focus != "calc-programmer" {
			s.SetFocus("calc-programmer")
		}
		switch k {
		case "ac":
			p.Input = "0"
			s.SetFocus("calc-programmer")
		case "back":
			s.Erase()
		case "eq":
			if v, e := s.ProgrammerResult(); e == nil {
				p.Input = v
				s.SetFocus("calc-programmer")
			} else {
				s.Status = e.Error()
			}
		case "not":
			if p.Input == "" {
				s.ReplaceText("~")
			} else {
				p.Input = "~(" + p.Input + ")"
				s.SetFocus("calc-programmer")
			}
		default:
			if len(k) == 1 {
				d := programmerDigit(byte(strings.ToLower(k)[0]))
				if d >= 0 {
					if d >= p.Base {
						return true
					}
					if p.Input == "0" {
						p.Input = ""
						s.SetFocus("calc-programmer")
					}
					s.ReplaceText(strings.ToUpper(k))
					return true
				}
			}
			switch k {
			case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", "(", ")":
				s.ReplaceText(k)
			}
		}
	}
	return true
}
