package edit

import cobolnum "github.com/RustLangLatam/cobolnum-go"

// role marks a currency or sign token that is part of a floating string.
const (
	roleNone  byte = iota
	roleLead       // first symbol of the string
	roleFloat      // a later symbol
)

func isInsertion(t byte) bool {
	return t == 'B' || t == '0' || t == '/' || t == tGroup
}

// floatGroup returns the last index of the floating string that starts at i
// (token t), and how many t symbols it holds. Insertion characters, the point
// and V may sit between the symbols; the string ends at its last symbol.
func floatGroup(toks []byte, i int) (last, count int) {
	t := toks[i]
	last, count = i, 1
	for k := i + 1; k < len(toks); k++ {
		switch {
		case toks[k] == t:
			last, count = k, count+1
		case isInsertion(toks[k]) || toks[k] == tPoint || toks[k] == 'V':
		default:
			return last, count
		}
	}
	return last, count
}

// editState is the left-to-right validation state of a numeric-edited picture.
type editState struct {
	leadSign, leadCur, trailSign bool
	floatSym                     byte // 0, tCur, '+' or '-'
	nines                        int
	suppCh                       byte // 'Z' or '*'
	digitSeen                    bool
	pointSeen                    bool // point or V
	suppAfterPoint               bool
	floatAfterPoint              bool
	prefix                       bool // nothing but a fixed leading sign or currency so far
	trailP                       int
	signAny                      bool
}

func (p *Picture) parseEdited(toks []byte) error {
	roles := make([]byte, len(toks))
	st := editState{prefix: true}
	ip, dp := 0, 0
	addDigit := func() {
		if st.pointSeen {
			dp++
		} else {
			ip++
		}
	}
	for i, t := range toks {
		if st.trailSign {
			return perr("nothing may follow the trailing sign, CR or DB")
		}
		if st.trailP > 0 && t != 'P' {
			return perr("only P may follow a trailing P")
		}
		if roles[i] != roleNone {
			if st.pointSeen {
				st.floatAfterPoint = true
			}
			if roles[i] == roleFloat {
				addDigit()
			}
			st.digitSeen, st.prefix = true, false
			continue
		}
		switch t {
		case '9':
			if st.suppAfterPoint {
				return perr("9 cannot follow Z or * after the decimal point")
			}
			if st.floatAfterPoint {
				return perr("9 cannot follow a floating string that reaches past the decimal point")
			}
			st.nines++
			st.digitSeen, st.prefix = true, false
			addDigit()
		case 'Z', '*':
			switch {
			case st.floatSym != 0:
				return perr("Z and * cannot follow a floating insertion string")
			case st.nines > 0:
				return perr("Z and * cannot follow 9")
			case st.suppCh != 0 && st.suppCh != t:
				return perr("Z and * cannot both occur")
			}
			st.suppCh = t
			st.suppAfterPoint = st.suppAfterPoint || st.pointSeen
			st.digitSeen, st.prefix = true, false
			addDigit()
		case tCur, '+', '-':
			if err := p.symbol(toks, roles, i, &st); err != nil {
				return err
			}
		case tCR, tDB:
			if !st.digitSeen {
				return perr("CR and DB must follow the digit positions")
			}
			if st.signAny {
				return perr("only one of + - CR DB may be used")
			}
			st.trailSign, st.signAny, st.prefix = true, true, false
		case 'B', '0', '/', tGroup:
			st.prefix = false
		case tPoint, 'V':
			if st.pointSeen {
				return perr("the decimal point (or V) may occur only once")
			}
			st.pointSeen, st.prefix = true, false
			p.hasV = p.hasV || t == 'V'
		case 'P':
			if !st.digitSeen || st.pointSeen {
				return perr("P is allowed only after the integer digit positions")
			}
			st.trailP++
			st.prefix = false
		default:
			return perr("symbol %q is not allowed in a numeric-edited picture", displayTok(t))
		}
	}
	if ip+dp == 0 {
		return perr("a numeric-edited picture needs a digit position")
	}
	if ip+dp > maxEditDigits {
		return perr("%d digit positions exceed %d", ip+dp, maxEditDigits)
	}
	p.cat = NumericEdited
	p.ip, p.dp, p.pscl = ip, dp, st.trailP
	p.sign = st.signAny
	p.floatPast, p.trailSign = st.floatAfterPoint, st.trailSign
	p.star = st.suppCh == '*'
	p.pic = cobolnum.Pic{Digits: ip + dp, Scale: dp - st.trailP, Signed: p.sign}
	if p.pic.Validate() != nil {
		return perr("scale %d out of range", p.pic.Scale)
	}
	p.build(toks, roles, st)
	return nil
}

// symbol validates a currency or sign token and marks floating strings.
func (p *Picture) symbol(toks, roles []byte, i int, st *editState) error {
	t := toks[i]
	sign := t != tCur
	if st.digitSeen {
		if !sign {
			return perr("a currency symbol cannot follow a digit position")
		}
		if st.signAny {
			return perr("only one of + - CR DB may be used")
		}
		st.trailSign, st.signAny, st.prefix = true, true, false
		return nil
	}
	if last, count := floatGroup(toks, i); count >= 2 {
		if st.floatSym != 0 {
			return perr("only one floating insertion string may occur")
		}
		if sign && st.signAny {
			return perr("only one of + - CR DB may be used")
		}
		st.floatSym = t
		if sign {
			st.signAny = true
		}
		roles[i] = roleLead
		for k := i + 1; k <= last; k++ {
			if toks[k] == t {
				roles[k] = roleFloat
			}
		}
		// the lead symbol is handled here, the rest by the roles branch.
		st.digitSeen, st.prefix = true, false
		return nil
	}
	if !st.prefix {
		return perr("a fixed leading %s must come first", map[bool]string{true: "sign", false: "currency symbol"}[sign])
	}
	if sign {
		if i != 0 {
			return perr("a fixed leading sign must be the first symbol")
		}
		st.leadSign, st.signAny = true, true
		return nil
	}
	if st.leadCur {
		return perr("a fixed leading currency symbol may occur only once")
	}
	st.leadCur = true
	return nil
}

// build turns the validated tokens into positions.
func (p *Picture) build(toks, roles []byte, st editState) {
	curLen := len(p.cur)
	for i, t := range toks {
		switch {
		case roles[i] == roleLead:
			p.fstart = len(p.pos)
			if t == tCur {
				p.fsym = p.cur
				for k := 0; k < curLen; k++ {
					p.pos = append(p.pos, position{kFloatLead, p.cur[k]})
				}
			} else {
				p.fsym, p.fsign, p.fplus = string(rune(t)), true, t == '+'
				p.pos = append(p.pos, position{kFloatLead, t})
			}
			continue
		case roles[i] == roleFloat:
			p.pos = append(p.pos, position{kFloat, t})
			p.fend = len(p.pos) - 1
			continue
		}
		switch t {
		case '9':
			p.pos = append(p.pos, position{kNine, '9'})
		case 'Z':
			p.pos = append(p.pos, position{kZ, 'Z'})
		case '*':
			p.pos = append(p.pos, position{kStar, '*'})
		case tCur:
			for k := 0; k < curLen; k++ {
				p.pos = append(p.pos, position{kCur, p.cur[k]})
			}
		case '+', '-':
			k := kSignTrail
			if i == 0 && st.leadSign {
				k = kSignLead
			}
			p.pos = append(p.pos, position{k, t})
		case tCR:
			p.pos = append(p.pos, position{kCR, 'C'}, position{kCR, 'R'})
		case tDB:
			p.pos = append(p.pos, position{kDB, 'D'}, position{kDB, 'B'})
		case 'B':
			p.pos = append(p.pos, position{kIns, ' '})
		case '0', '/':
			p.pos = append(p.pos, position{kIns, t})
		case tGroup:
			g := byte(',')
			if p.opt.DecimalPointIsComma {
				g = '.'
			}
			p.pos = append(p.pos, position{kIns, g})
		case tPoint:
			p.pos = append(p.pos, position{kPoint, p.point})
		}
	}
}
