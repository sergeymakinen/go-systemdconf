package ast

import (
	"cmp"
	"errors"
	"io"
	"reflect"
	"strconv"
	"strings"
)

const (
	newline           = "\n"
	keyValueDelimiter = "="
	lineBreakChars    = "\n\r\x00"
)

// Fprint "pretty-prints" an AST node to output.
// It calls [Printer.Fprint] with default settings.
func Fprint(output io.Writer, node Node) error {
	return (&Printer{}).Fprint(output, node)
}

// A Printer controls the output of Fprint.
type Printer struct {
	Newline           string // default: "\n"
	KeyValueDelimiter string // default: "="
}

// Fprint "pretty-prints" an AST node to output for a given configuration.
func (p *Printer) Fprint(output io.Writer, node Node) error {
	if v := reflect.ValueOf(node); !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
		return nil
	}
	switch v := node.(type) {
	case *File:
		var lastSection *Section
		for _, n := range v.Children {
			if section, ok := n.(*Section); ok {
				lastSection = section
			}
		}
		for _, n := range v.Children {
			if err := p.Fprint(output, n); err != nil {
				return err
			}
			if section, ok := n.(*Section); ok && section != lastSection {
				if _, err := output.Write([]byte(cmp.Or(p.Newline, newline))); err != nil {
					return err
				}
			}
		}
	case *Comment:
		text := strings.Trim(v.Text, whitespaceChars)
		if strings.ContainsAny(text, lineBreakChars) {
			return errors.New("line break in comment " + strconv.Quote(text))
		}
		if text != "" && !strings.ContainsAny(text[:1], commentChars) {
			return errors.New("missing # or ; in comment " + strconv.Quote(text))
		}
		if _, err := output.Write([]byte(text + cmp.Or(p.Newline, newline))); err != nil {
			return err
		}
	case *Section:
		if !isValidSectionName(v.Name) {
			return errors.New("invalid section name " + strconv.Quote(v.Name))
		}
		if _, err := output.Write([]byte("[" + v.Name + "]" + cmp.Or(p.Newline, newline))); err != nil {
			return err
		}
		for _, n := range v.Children {
			if err := p.Fprint(output, n); err != nil {
				return err
			}
		}
	case *Entry:
		key, value := strings.Trim(v.Key, whitespaceChars), strings.Trim(v.Value, whitespaceChars)
		if key == "" || strings.ContainsAny(key, lineBreakChars+"=") || strings.ContainsAny(key[:1], commentChars+"[") {
			return errors.New("invalid key name " + strconv.Quote(key))
		}
		if strings.ContainsAny(value, lineBreakChars) {
			return errors.New("line break in value of " + strconv.Quote(key))
		}
		if hasTrailingUnescapedBackslash(value) {
			value += " "
		}
		if _, err := output.Write([]byte(key + cmp.Or(p.KeyValueDelimiter, keyValueDelimiter) + value + cmp.Or(p.Newline, newline))); err != nil {
			return err
		}
	default:
		return errors.New("unknown node type " + strconv.Quote(reflect.TypeOf(node).String()))
	}
	return nil
}
