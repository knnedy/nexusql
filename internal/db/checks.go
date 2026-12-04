package db

import (
	"strconv"
	"strings"
	"time"

	"github.com/knnedy/nexusql/internal/sqlscan"
)

// Token is one lexical token of a SQL expression.
type Token struct {
	Kind     byte // 'w' word, 'i' quoted identifier, 's' string, else the punctuation itself
	Text     string
	Pos, End int // byte offsets of the token in the source
}

// IsWord reports whether t is the keyword w, ignoring case.
func (t Token) IsWord(w string) bool { return t.Kind == 'w' && strings.EqualFold(t.Text, w) }

// AllowedIn matches a CHECK body listing string values: col IN ('a', ...) or
// col = 'a', with optional outer parens. Dialects strip their own syntax first.
func AllowedIn(t []Token) (string, []string, bool) {
	for len(t) >= 2 && t[0].Kind == '(' && Closing(t, 0) == len(t)-1 {
		t = t[1 : len(t)-1]
	}
	if len(t) < 3 || (t[0].Kind != 'w' && t[0].Kind != 'i') {
		return "", nil, false
	}
	if len(t) == 3 && t[1].Kind == '=' && t[2].Kind == 's' {
		return t[0].Text, []string{t[2].Text}, true
	}
	if len(t) < 5 || !t[1].IsWord("IN") || t[2].Kind != '(' || Closing(t, 2) != len(t)-1 {
		return "", nil, false
	}
	var vals []string
	for j, tk := range t[3 : len(t)-1] {
		switch {
		case j%2 == 0 && tk.Kind == 's':
			vals = append(vals, tk.Text)
		case j%2 == 1 && tk.Kind == ',':
		default:
			return "", nil, false
		}
	}
	if len(vals) == 0 || t[len(t)-2].Kind != 's' {
		return "", nil, false
	}
	return t[0].Text, vals, true
}

// RangeOf reads a CHECK body bounding one column by numbers: comparisons with a
// literal and BETWEEN, joined by AND. Dialects strip their own syntax first.
func RangeOf(t []Token) (string, Range, bool) {
	t = unwrap(t)
	var col string
	var r *Range
	for len(t) > 0 {
		end, between := len(t), false
		for j, depth := 0, 0; j < len(t); j++ {
			switch {
			case t[j].Kind == '(':
				depth++
			case t[j].Kind == ')':
				depth--
			case depth == 0 && t[j].IsWord("BETWEEN"):
				between = true
			case depth == 0 && t[j].IsWord("AND") && between:
				between = false
			case depth == 0 && t[j].IsWord("AND"):
				end = j
			}
			if end != len(t) {
				break
			}
		}
		c, part, ok := bound(unwrap(t[:end]))
		if !ok || (col != "" && c != col) {
			return "", Range{}, false
		}
		col, r = c, r.Narrow(part)
		if end == len(t) {
			break
		}
		t = t[end+1:]
	}
	if r == nil {
		return "", Range{}, false
	}
	return col, *r, true
}

// bound reads one comparison: col op n, n op col, or col BETWEEN n AND m.
func bound(t []Token) (string, Range, bool) {
	if len(t) >= 5 && isColumn(t[0]) && t[1].IsWord("BETWEEN") {
		for k := 3; k < len(t); k++ {
			if !t[k].IsWord("AND") {
				continue
			}
			lo, ok1 := literal(t[2:k])
			hi, ok2 := literal(t[k+1:])
			if ok1 && ok2 {
				return t[0].Text, Range{Min: &lo, Max: &hi}, true
			}
		}
		return "", Range{}, false
	}
	for k := 1; k < len(t); k++ {
		if t[k].Kind != '<' && t[k].Kind != '>' && t[k].Kind != '=' {
			continue
		}
		op, rhs := string(t[k].Kind), k+1
		if rhs < len(t) && t[rhs].Kind == '=' {
			op, rhs = op+"=", rhs+1
		}
		left, right := t[:k], t[rhs:]
		if len(left) == 1 && isColumn(left[0]) {
			if n, ok := literal(right); ok {
				return left[0].Text, compare(op, n), true
			}
		}
		if len(right) == 1 && isColumn(right[0]) {
			if n, ok := literal(left); ok {
				flip := map[string]string{"<": ">", "<=": ">=", ">": "<", ">=": "<=", "=": "="}
				return right[0].Text, compare(flip[op], n), true
			}
		}
		return "", Range{}, false
	}
	return "", Range{}, false
}

// compare is the range of col op n.
func compare(op string, n float64) Range {
	switch op {
	case ">":
		return Range{Min: &n, MinExclusive: true}
	case ">=":
		return Range{Min: &n}
	case "<":
		return Range{Max: &n, MaxExclusive: true}
	case "=":
		return Range{Min: &n, Max: &n}
	}
	return Range{Max: &n}
}

// LengthOf reads a CHECK body bounding one column's text length: RangeOf's shapes on
// length(col), char_length(col), character_length(col) or octet_length(col), and no bare column.
func LengthOf(t []Token) (string, Range, bool) {
	var out []Token
	for i := 0; i < len(t); i++ {
		tk := t[i]
		isLen := tk.IsWord("length") || tk.IsWord("char_length") || tk.IsWord("character_length") ||
			tk.IsWord("octet_length") // MariaDB stores LENGTH as octet_length; both count bytes
		if isLen && i+1 < len(t) && t[i+1].Kind == '(' {
			end := Closing(t, i+1)
			arg := unwrap(t[i+2 : end])
			if len(arg) != 1 || !isColumn(arg[0]) {
				return "", Range{}, false
			}
			out, i = append(out, arg[0]), end
			continue
		}
		if isColumn(tk) && !tk.IsWord("AND") && !tk.IsWord("BETWEEN") {
			return "", Range{}, false // a column outside length(): not a length bound
		}
		out = append(out, tk)
	}
	return RangeOf(out) // with no length() call, a column was refused above or none is bounded
}

// OrderOf reads a CHECK body comparing two columns: a < b, a <= b, a > b or a >= b.
func OrderOf(t []Token) (Order, bool) {
	t = unwrap(t)
	if len(t) < 3 || !isColumn(t[0]) || !isColumn(t[len(t)-1]) {
		return Order{}, false
	}
	op := ""
	for _, tk := range t[1 : len(t)-1] {
		if tk.Kind != '<' && tk.Kind != '>' && tk.Kind != '=' {
			return Order{}, false
		}
		op += string(tk.Kind)
	}
	a, b := t[0].Text, t[len(t)-1].Text
	switch op {
	case "<", "<=":
		return Order{Low: a, High: b, Strict: op == "<"}, true
	case ">", ">=":
		return Order{Low: b, High: a, Strict: op == ">"}, true
	}
	return Order{}, false
}

// literal reads a signed numeric literal, which the tokenizer splits at '.', or a quoted date
// or timestamp as Unix seconds (UTC). Postgres quotes negatives ('-100'::integer); MySQL prints -(100).
func literal(t []Token) (float64, bool) {
	t = unwrap(t)
	if len(t) == 1 && t[0].Kind == 's' {
		if n, err := strconv.ParseFloat(t[0].Text, 64); err == nil {
			return n, true
		}
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05"} {
			if at, err := time.Parse(layout, t[0].Text); err == nil {
				return float64(at.Unix()), true
			}
		}
		return 0, false
	}
	if len(t) > 1 && (t[0].Kind == '-' || t[0].Kind == '+') && t[1].Kind == '(' {
		n, ok := literal(t[1:])
		if t[0].Kind == '-' {
			n = -n
		}
		return n, ok
	}
	var b strings.Builder
	for i, tk := range t {
		switch {
		case i == 0 && (tk.Kind == '-' || tk.Kind == '+'), tk.Kind == '.':
			b.WriteByte(tk.Kind)
		case tk.Kind == 'w':
			b.WriteString(tk.Text)
		default:
			return 0, false
		}
	}
	n, err := strconv.ParseFloat(b.String(), 64)
	return n, err == nil
}

func isColumn(t Token) bool {
	if t.Kind == 'i' {
		return true
	}
	_, err := strconv.ParseFloat(t.Text, 64)
	return t.Kind == 'w' && err != nil
}

// unwrap drops parentheses that enclose all of t.
func unwrap(t []Token) []Token {
	for len(t) >= 2 && t[0].Kind == '(' && Closing(t, 0) == len(t)-1 {
		t = t[1 : len(t)-1]
	}
	return t
}

// Closing returns the index of the parenthesis closing the one at open.
func Closing(t []Token, open int) int {
	depth := 0
	for j := open; j < len(t); j++ {
		switch t[j].Kind {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return j
			}
		}
	}
	return len(t) - 1
}

// Tokenize splits s into tokens, dropping comments; syn gives the dialect's
// bracket identifiers and backslash escapes.
func Tokenize(s string, syn sqlscan.Syntax) []Token {
	var out []Token
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			if j := strings.Index(s[i+2:], "*/"); j >= 0 {
				i += j + 4
			} else {
				i = len(s)
			}
		case c == '\'' || c == '"' || c == '`':
			text, next := quoted(s, i, c, c == '\'' && syn.BackslashEscapes)
			kind := byte('i')
			if c == '\'' {
				kind = 's'
			}
			out, i = append(out, Token{kind, text, i, next}), next
		case c == '[' && syn.Brackets:
			j := strings.IndexByte(s[i:], ']')
			if j < 0 {
				j = len(s) - i - 1
			}
			out, i = append(out, Token{'i', s[i+1 : i+j], i, i + j + 1}), i+j+1
		case c == '_' || c >= 0x80 || (c|0x20 >= 'a' && c|0x20 <= 'z') || (c >= '0' && c <= '9'):
			j := i + 1
			for j < len(s) && (s[j] == '_' || s[j] == '$' || s[j] >= 0x80 ||
				(s[j]|0x20 >= 'a' && s[j]|0x20 <= 'z') || (s[j] >= '0' && s[j] <= '9')) {
				j++
			}
			out, i = append(out, Token{'w', s[i:j], i, j}), j
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		default:
			out, i = append(out, Token{c, string(c), i, i + 1}), i+1
		}
	}
	return out
}

// quoted reads the quoted text starting at i, where a doubled quote is one
// quote and, with backslashes, \x is x.
func quoted(s string, i int, q byte, backslashes bool) (string, int) {
	var b strings.Builder
	for j := i + 1; j < len(s); j++ {
		switch {
		case backslashes && s[j] == '\\' && j+1 < len(s):
			b.WriteByte(s[j+1])
			j++
		case s[j] == q && j+1 < len(s) && s[j+1] == q:
			b.WriteByte(q)
			j++
		case s[j] == q:
			return b.String(), j + 1
		default:
			b.WriteByte(s[j])
		}
	}
	return b.String(), len(s)
}

// ApplyChecks sets the facts t's CHECK constraints give: allowed values, numeric bounds,
// text lengths and column order. clean strips the dialect's own syntax (casts, charset introducers) from each body.
func (t *Table) ApplyChecks(syn sqlscan.Syntax, clean func([]Token) []Token) {
	for _, c := range t.Checks {
		body := Tokenize(c.Expr, syn)
		if clean != nil {
			body = clean(body)
		}
		if col, vals, ok := AllowedIn(body); ok {
			if f := t.fieldNamed(col); f != nil {
				f.Allowed = vals
			}
		}
		if col, r, ok := RangeOf(body); ok {
			if f := t.fieldNamed(col); f != nil {
				f.Range = f.Range.Narrow(r)
			}
		}
		if col, r, ok := LengthOf(body); ok {
			if f := t.fieldNamed(col); f != nil {
				f.Length = f.Length.Narrow(r)
			}
		}
		if o, ok := OrderOf(body); ok {
			low, high := t.fieldNamed(o.Low), t.fieldNamed(o.High)
			if low != nil && high != nil {
				t.Ordered = append(t.Ordered, Order{Low: low.Name, High: high.Name, Strict: o.Strict})
			}
		}
	}
}

// fieldNamed finds a field by name, else ignoring case as SQLite and MySQL names do.
func (t *Table) fieldNamed(name string) *Field {
	for i := range t.Fields {
		if t.Fields[i].Name == name {
			return &t.Fields[i]
		}
	}
	for i := range t.Fields {
		if strings.EqualFold(t.Fields[i].Name, name) {
			return &t.Fields[i]
		}
	}
	return nil
}
