package ast

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

var (
	ErrLineTooLong             = errors.New("line too long")
	ErrContinuationLineTooLong = errors.New("continuation line too long")
	ErrMissingBracket          = errors.New("missing ] in section header")
	ErrInvalidSectionName      = errors.New("invalid section name")
	ErrMissingSection          = errors.New("entry outside of section")
	ErrMissingEqual            = errors.New("missing =")
	ErrMissingKey              = errors.New("missing key name before =")
)

const (
	maxLineLength   = 1024 * 1024
	whitespaceChars = " \t\n\r"
	commentChars    = ";#"
	bom             = "\ufeff"
)

// Parse parses a systemd configuration file and returns its File node.
//
// Parse uses a systemd config file parser which conforms systemd.syntax
// and follows conventions defined by a default C parser
// (see https://github.com/systemd/systemd/blob/main/src/shared/conf-parser.c for details).
//
// Like systemd, Parse skips lines outside of a section and lines without a key name or =.
// Their errors are reported in File.LineErrors.
func Parse(r io.Reader) (*File, error) {
	p := &parser{r: bufio.NewReader(r)}
	if err := p.parse(); err != nil {
		return nil, err
	}
	return p.file, nil
}

type parser struct {
	r       *bufio.Reader
	buf     bytes.Buffer
	file    *File
	section *Section
	pos     Position
}

func (p *parser) parse() error {
	p.pos = Position{
		Line:   1,
		Column: 1,
	}
	p.file = &File{
		pos: p.pos,
	}
	p.section = nil
	var (
		eof, bomSeen                     bool
		continuation                     bytes.Buffer
		continuationPos, continuationEnd Position
		continuationComments             []*Comment
	)
	for !eof {
		s, begin, end, err := p.readLine()
		if err != nil {
			if err != io.EOF {
				return err
			}
			eof = true
		}
		if len(s) == 0 && (eof || continuation.Len() == 0) {
			continue
		}
		// It may sound funny, but it's like systemd: one BOM per file is skipped, at start of any line.
		if !bomSeen {
			if s, bomSeen = strings.CutPrefix(s, bom); bomSeen {
				begin.Offset += len(bom)
				begin.Column++
			}
		}
		if strings.IndexAny(strings.TrimLeft(s, whitespaceChars), commentChars) == 0 {
			s = p.trimRight(p.trimLeft(s, &begin), &end)
			n := &Comment{
				Text: s,
				pos:  begin,
				end:  end,
			}
			if p.section != nil {
				if continuation.Len() > 0 {
					continuationComments = append(continuationComments, n)
				} else {
					p.section.Children = append(p.section.Children, n)
				}
			} else {
				p.file.Children = append(p.file.Children, n)
			}
			continue
		}
		if continuation.Len()+len(s) > maxLineLength {
			return &ParseError{
				Err: ErrContinuationLineTooLong,
				Pos: end,
			}
		}
		if hasTrailingUnescapedBackslash(s) {
			if continuation.Len() == 0 {
				continuationPos = begin
			}
			s = s[:len(s)-1] + " "
			continuation.WriteString(s)
			if p.trimRight(s, &end) != "" {
				continuationEnd = end
			}
			continue
		} else if continuation.Len() > 0 {
			blank := strings.Trim(s, whitespaceChars) == ""
			continuation.WriteString(s)
			s = continuation.String()
			continuation.Reset()
			begin = continuationPos
			if blank {
				s = strings.TrimRight(s, whitespaceChars)
				end = continuationEnd
			}
		}
		if err := p.parseLine(s, begin, end); err != nil {
			return err
		}
		if len(continuationComments) > 0 {
			for _, c := range continuationComments {
				p.section.Children = append(p.section.Children, c)
			}
			continuationComments = nil
		}
	}
	if continuation.Len() > 0 {
		if err := p.parseLine(strings.TrimRight(continuation.String(), whitespaceChars), continuationPos, continuationEnd); err != nil {
			return err
		}
		for _, c := range continuationComments {
			p.section.Children = append(p.section.Children, c)
		}
	}
	p.file.end = p.pos
	return nil
}

func (p *parser) parseLine(s string, pos, end Position) error {
	s = p.trimRight(p.trimLeft(s, &pos), &end)
	if len(s) == 0 {
		return nil
	}
	if strings.HasPrefix(s, "[") {
		if !strings.HasSuffix(s, "]") {
			return &ParseError{
				Err: ErrMissingBracket,
				Pos: end,
			}
		}
		name := s[1 : len(s)-1]
		if !isValidSectionName(name) {
			return &ParseError{
				Err: ErrInvalidSectionName,
				Pos: end,
			}
		}

		p.section = &Section{
			Name: name,
			pos:  pos,
			end:  end,
		}
		p.file.Children = append(p.file.Children, p.section)
		return nil
	}
	if p.section == nil {
		p.addLineError(ErrMissingSection, end)
		return nil
	}
	parts := strings.SplitN(s, "=", 2)
	if len(parts) == 1 {
		p.addLineError(ErrMissingEqual, end)
		return nil
	}
	if len(parts[0]) == 0 {
		p.addLineError(ErrMissingKey, end)
		return nil
	}
	p.section.Children = append(p.section.Children, &Entry{
		Key:   strings.TrimRight(parts[0], whitespaceChars),
		Value: strings.TrimLeft(parts[1], whitespaceChars),
		pos:   pos,
		end:   end,
	})
	return nil
}

func (p *parser) addLineError(err error, pos Position) {
	p.file.LineErrors = append(p.file.LineErrors, &ParseError{
		Err: err,
		Pos: pos,
	})
}

// readLine reads a next line until it meets \n\r\0 in every combination (\0 must be last).
// It follows rules from the original C code:
//
//	Previous char was a NUL? This is not an EOL, but the previous char was? This type of
//	EOL marker has been seen right before?  In either of these three cases we are
//	done.
func (p *parser) readLine() (s string, pos, end Position, err error) {
	var (
		done    bool
		r       rune
		size    int
		prevEnd *Position
	)
	metEOL := map[rune]bool{}
	unread := func() {
		_ = p.r.UnreadRune()
		p.pos.Offset -= size
		p.pos.Column--
		if prevEnd != nil {
			end = *prevEnd
		}
		p.pos.Line++
		p.pos.Column = 1
		err = nil
	}
	pos, end = p.pos, p.pos
	p.buf.Reset()
	for !done {
		r, size, err = p.r.ReadRune()
		if err != nil {
			if err != io.EOF {
				err = &ParseError{
					Err: err,
					Pos: p.pos,
				}
				return
			}
			if len(metEOL) > 0 {
				unread()
			}
			break
		}
		prevEnd = nil
		switch r {
		case 0:
			done = true
		case '\n', '\r':
			if _, ok := metEOL[r]; ok {
				unread()
				done = true
			} else {
				metEOL[r] = true
			}
		default:
			if len(metEOL) > 0 {
				unread()
				done = true
			} else {
				prevEnd = &end
				end = p.pos
				p.pos.Column++
				p.buf.WriteRune(r)
				if p.buf.Len() > maxLineLength {
					err = &ParseError{
						Err: ErrLineTooLong,
						Pos: end,
					}
					return
				}
			}
		}
		p.pos.Offset += size
	}
	s = p.buf.String()
	return
}

func (p *parser) trimLeft(s string, pos *Position) string {
	i := 0
	for i < len(s) {
		r, w := utf8.DecodeRuneInString(s[i:])
		if !strings.ContainsRune(whitespaceChars, r) {
			break
		}
		pos.Offset += w
		pos.Column += 1
		i += w
	}
	return s[i:]
}

func (p *parser) trimRight(s string, end *Position) string {
	i := len(s)
	for i > 0 {
		r, w := utf8.DecodeLastRuneInString(s[:i])
		if !strings.ContainsRune(whitespaceChars, r) {
			break
		}
		end.Offset -= w
		end.Column -= 1
		i -= w
	}
	return s[:i]
}

func hasTrailingUnescapedBackslash(s string) bool {
	return (len(s)-len(strings.TrimRight(s, "\\")))%2 != 0
}

// isValidSectionName follows string_is_safe from systemd.
func isValidSectionName(s string) bool {
	return s != "" && !strings.ContainsAny(s, `\"'*?[`) && !strings.ContainsFunc(s, func(r rune) bool {
		return r < ' ' || r == 0x7f
	})
}
