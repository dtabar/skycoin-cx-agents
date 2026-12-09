package main

import (
	"fmt"
	"unicode/utf8"
)

// StrictJSONCheck returns nil when text is one JSON value by RFC 8259 with
// only white space around it, in UTF-8 (section 8.1). It is written apart
// from cJSON so that it can judge what the ports and cJSON print.
func StrictJSONCheck(text string) error {
	if !utf8.ValidString(text) {
		return fmt.Errorf("not UTF-8")
	}
	p := strictParser{text: text}
	p.space()
	if err := p.value(0); err != nil {
		return err
	}
	p.space()
	if p.at < len(text) {
		return fmt.Errorf("text after the value at byte %d", p.at)
	}
	return nil
}

type strictParser struct {
	text string
	at   int
}

func (p *strictParser) space() {
	for p.at < len(p.text) && (p.text[p.at] == ' ' || p.text[p.at] == '\t' || p.text[p.at] == '\n' || p.text[p.at] == '\r') {
		p.at++
	}
}

func (p *strictParser) fail(what string) error {
	return fmt.Errorf("%s at byte %d", what, p.at)
}

func (p *strictParser) value(depth int) error {
	if depth > 1000 {
		return p.fail("nesting deeper than 1000")
	}
	if p.at >= len(p.text) {
		return p.fail("no value")
	}
	for _, literal := range []string{"null", "true", "false"} {
		if len(p.text)-p.at >= len(literal) && p.text[p.at:p.at+len(literal)] == literal {
			p.at += len(literal)
			return nil
		}
	}
	switch c := p.text[p.at]; {
	case c == '"':
		return p.string()
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	case c == '[' || c == '{':
		closing := byte(']')
		if c == '{' {
			closing = '}'
		}
		p.at++
		p.space()
		if p.at < len(p.text) && p.text[p.at] == closing {
			p.at++
			return nil
		}
		for {
			p.space()
			if c == '{' {
				if p.at >= len(p.text) || p.text[p.at] != '"' {
					return p.fail("no member name")
				}
				if err := p.string(); err != nil {
					return err
				}
				p.space()
				if p.at >= len(p.text) || p.text[p.at] != ':' {
					return p.fail("no colon")
				}
				p.at++
				p.space()
			}
			if err := p.value(depth + 1); err != nil {
				return err
			}
			p.space()
			if p.at < len(p.text) && p.text[p.at] == ',' {
				p.at++
				continue
			}
			if p.at < len(p.text) && p.text[p.at] == closing {
				p.at++
				return nil
			}
			return p.fail("no comma or closing bracket")
		}
	}
	return p.fail("no value")
}

func (p *strictParser) string() error {
	p.at++
	for p.at < len(p.text) {
		c := p.text[p.at]
		switch {
		case c == '"':
			p.at++
			return nil
		case c < 0x20:
			return p.fail("raw control byte in a string")
		case c == '\\':
			if p.at+1 >= len(p.text) {
				return p.fail("string ends in a backslash")
			}
			switch p.text[p.at+1] {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				p.at += 2
			case 'u':
				code, ok := p.hex4(p.at + 2)
				if !ok {
					return p.fail("bad \\u escape")
				}
				p.at += 6
				if code >= 0xDC00 && code <= 0xDFFF {
					return p.fail("lone low surrogate")
				}
				if code >= 0xD800 && code <= 0xDBFF {
					low, ok := p.hex4(p.at + 2)
					if p.at+1 >= len(p.text) || p.text[p.at] != '\\' || p.text[p.at+1] != 'u' || !ok || low < 0xDC00 || low > 0xDFFF {
						return p.fail("high surrogate without its pair")
					}
					p.at += 6
				}
			default:
				return p.fail("bad escape")
			}
		default:
			p.at++
		}
	}
	return p.fail("no closing quote")
}

func (p *strictParser) hex4(at int) (int, bool) {
	if at+4 > len(p.text) {
		return 0, false
	}
	code := 0
	for _, c := range []byte(p.text[at : at+4]) {
		switch {
		case c >= '0' && c <= '9':
			code = code*16 + int(c-'0')
		case c >= 'a' && c <= 'f':
			code = code*16 + int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			code = code*16 + int(c-'A') + 10
		default:
			return 0, false
		}
	}
	return code, true
}

func (p *strictParser) number() error {
	digits := func() int {
		start := p.at
		for p.at < len(p.text) && p.text[p.at] >= '0' && p.text[p.at] <= '9' {
			p.at++
		}
		return p.at - start
	}
	if p.text[p.at] == '-' {
		p.at++
	}
	if p.at < len(p.text) && p.text[p.at] == '0' {
		p.at++
	} else if digits() == 0 {
		return p.fail("number without digits")
	}
	if p.at < len(p.text) && p.text[p.at] == '.' {
		p.at++
		if digits() == 0 {
			return p.fail("fraction without digits")
		}
	}
	if p.at < len(p.text) && (p.text[p.at] == 'e' || p.text[p.at] == 'E') {
		p.at++
		if p.at < len(p.text) && (p.text[p.at] == '+' || p.text[p.at] == '-') {
			p.at++
		}
		if digits() == 0 {
			return p.fail("exponent without digits")
		}
	}
	return nil
}
