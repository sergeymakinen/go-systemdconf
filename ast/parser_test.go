package ast

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestParseComplexFile(t *testing.T) {
	b, err := os.ReadFile("testdata/complex.conf")
	if err != nil {
		t.Fatal(err)
	}
	file, err := Parse(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("Parse() = _, %v; want nil", err)
	}
	expectedFile := &File{
		Children: Children{
			&Section{
				Name: "Section A",
				Children: Children{
					&Entry{
						Key:   "KeyOne",
						Value: "value 1",
						pos:   Position{15, 3, 1},
						end:   Position{36, 3, 22},
					},
					&Entry{
						Key:   "KeyTwo",
						Value: "value 2",
						pos:   Position{38, 4, 1},
						end:   Position{51, 4, 14},
					},
					&Comment{
						Text: "# a comment",
						pos:  Position{54, 6, 1},
						end:  Position{64, 6, 11},
					},
					&Entry{
						Key:   ".include",
						Value: "/usr/lib/systemd/system/httpd.service",
						pos:   Position{67, 8, 1},
						end:   Position{112, 8, 46},
					},
				},
				pos: Position{3, 2, 3},
				end: Position{13, 2, 13},
			},
			&Section{
				Name: "Section B",
				Children: Children{
					&Entry{
						Key:   "Setting",
						Value: `"something" "some thing" "…"`,
						pos:   Position{126, 10, 1},
						end:   Position{163, 10, 36},
					},
					&Entry{
						Key:   "KeyTwo",
						Value: "value 2         value 2 continued",
						pos:   Position{165, 11, 1},
						end:   Position{205, 12, 24},
					},
				},
				pos: Position{114, 9, 1},
				end: Position{124, 9, 11},
			},
			&Section{
				Name: "Section C",
				Children: Children{
					&Entry{
						Key:   "KeyThree",
						Value: "value 2        value 2 continued        continued 3",
						pos:   Position{220, 15, 1},
						end:   Position{336, 19, 18},
					},
					&Comment{
						Text: `# this line is ignored\`,
						pos:  Position{242, 16, 5},
						end:  Position{264, 16, 27},
					},
					&Comment{
						Text: "; this line is ignored too",
						pos:  Position{266, 17, 1},
						end:  Position{291, 17, 26},
					},
					&Comment{
						Text: ";      test",
						pos:  Position{338, 20, 1},
						end:  Position{348, 20, 11},
					},
				},
				pos: Position{208, 14, 1},
				end: Position{218, 14, 11},
			},
		},
		pos: Position{0, 1, 1},
		end: Position{353, 24, 1},
	}
	if diff := cmp.Diff(expectedFile, file, cmp.AllowUnexported(File{}, Section{}, Entry{}, Comment{})); diff != "" {
		t.Errorf("Parser.Parse() mismatch (-want +got):\n%s", diff)
	}
}

func TestParseEdgeCases(t *testing.T) {
	entry := func(key, value string, pos, end Position) *Entry {
		return &Entry{
			Key:   key,
			Value: value,
			pos:   pos,
			end:   end,
		}
	}
	tests := []struct {
		name, contents     string
		expectedChildren   Children
		expectedLineErrors []ParseError
		expectedErr        error
	}{
		{
			name:     "no trailing newline",
			contents: "[A]\nK=a",
			expectedChildren: Children{
				entry("K", "a", Position{4, 2, 1}, Position{6, 2, 3}),
			},
		},
		{
			name:     "empty line after continuation",
			contents: "[A]\nK=a \\\n\nB=c\n",
			expectedChildren: Children{
				entry("K", "a", Position{4, 2, 1}, Position{6, 2, 3}),
				entry("B", "c", Position{11, 4, 1}, Position{13, 4, 3}),
			},
		},
		{
			name:     "whitespace-only line after continuation",
			contents: "[A]\nK=a \\\n  \nB=c\n",
			expectedChildren: Children{
				entry("K", "a", Position{4, 2, 1}, Position{6, 2, 3}),
				entry("B", "c", Position{13, 4, 1}, Position{15, 4, 3}),
			},
		},
		{
			name:     "only backslash before empty line",
			contents: "[A]\n\\\n\nB=c\n",
			expectedChildren: Children{
				entry("B", "c", Position{7, 4, 1}, Position{9, 4, 3}),
			},
		},
		{
			name:     "only backslash before end of file",
			contents: "[A]\nK=a \\\n  \\",
			expectedChildren: Children{
				entry("K", "a", Position{4, 2, 1}, Position{6, 2, 3}),
			},
		},
		{
			name:     "even trailing backslashes",
			contents: "[A]\nK=a\\\\\nB=c\n",
			expectedChildren: Children{
				entry("K", `a\\`, Position{4, 2, 1}, Position{8, 2, 5}),
				entry("B", "c", Position{10, 3, 1}, Position{12, 3, 3}),
			},
		},
		{
			name:     "whitespace after trailing backslash",
			contents: "[A]\nK=a\\ \nB=c\n",
			expectedChildren: Children{
				entry("K", `a\`, Position{4, 2, 1}, Position{7, 2, 4}),
				entry("B", "c", Position{10, 3, 1}, Position{12, 3, 3}),
			},
		},
		{
			name:     "indented continuation",
			contents: "[A]\n  K=a \\\n    # x\n\t b \n",
			expectedChildren: Children{
				entry("K", "a  \t b", Position{6, 2, 3}, Position{22, 4, 3}),
				&Comment{
					Text: "# x",
					pos:  Position{16, 3, 5},
					end:  Position{18, 3, 7},
				},
			},
		},
		{
			name:     "comments in continuation before end of file",
			contents: "[A]\nK=a \\\n# x\n; y\n",
			expectedChildren: Children{
				entry("K", "a", Position{4, 2, 1}, Position{6, 2, 3}),
				&Comment{
					Text: "# x",
					pos:  Position{10, 3, 1},
					end:  Position{12, 3, 3},
				},
				&Comment{
					Text: "; y",
					pos:  Position{14, 4, 1},
					end:  Position{16, 4, 3},
				},
			},
		},
		{
			name:     "whitespace after section header",
			contents: "[A] \t\nK=a\n",
			expectedChildren: Children{
				entry("K", "a", Position{6, 2, 1}, Position{8, 2, 3}),
			},
		},
		{
			name:     "byte order mark",
			contents: "\ufeff[A]\nK=a\n",
			expectedChildren: Children{
				entry("K", "a", Position{7, 2, 1}, Position{9, 2, 3}),
			},
		},
		{
			name:     "line outside of section",
			contents: "B=c\n[A]\nK=a\n",
			expectedChildren: Children{
				entry("K", "a", Position{8, 3, 1}, Position{10, 3, 3}),
			},
			expectedLineErrors: []ParseError{{
				Err: ErrMissingSection,
				Pos: Position{2, 1, 3},
			}},
		},
		{
			name:     "missing =",
			contents: "[A]\nBc\nK=a\n",
			expectedChildren: Children{
				entry("K", "a", Position{7, 3, 1}, Position{9, 3, 3}),
			},
			expectedLineErrors: []ParseError{{
				Err: ErrMissingEqual,
				Pos: Position{5, 2, 2},
			}},
		},
		{
			name:     "missing key name",
			contents: "[A]\n=c\nK=a\n",
			expectedChildren: Children{
				entry("K", "a", Position{7, 3, 1}, Position{9, 3, 3}),
			},
			expectedLineErrors: []ParseError{{
				Err: ErrMissingKey,
				Pos: Position{5, 2, 2},
			}},
		},
		{
			name:        "too long section",
			contents:    "[Section " + strings.Repeat("x", maxLineLength) + "]\nKey=Value\n",
			expectedErr: ErrLineTooLong,
		},
		{
			name:        "missing ] in section header",
			contents:    "[Section\nKey=Value\n",
			expectedErr: ErrMissingBracket,
		},
		{
			name:        "empty section name",
			contents:    "[]\nKey=Value\n",
			expectedErr: ErrInvalidSectionName,
		},
		{
			name:        "glob in section name",
			contents:    "[Section*]\nKey=Value\n",
			expectedErr: ErrInvalidSectionName,
		},
		{
			name:        "control character in section name",
			contents:    "[Section\tA]\nKey=Value\n",
			expectedErr: ErrInvalidSectionName,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := Parse(strings.NewReader(tt.contents))
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("Parse() = _, %v; want %v", err, tt.expectedErr)
			}
			if err != nil {
				return
			}

			if offset := file.End().Offset; offset != len(tt.contents) {
				t.Errorf("File.End().Offset = %d; want %d", offset, len(tt.contents))
			}
			actual := file.Children[0].(*Section).Children
			if diff := cmp.Diff(tt.expectedChildren, actual, cmp.AllowUnexported(Entry{}, Comment{})); diff != "" {
				t.Errorf("Parse() mismatch (-want +got):\n%s", diff)
			}
			var lineErrors []ParseError
			for _, err := range file.LineErrors {
				lineErrors = append(lineErrors, *err)
			}
			if diff := cmp.Diff(tt.expectedLineErrors, lineErrors, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("File.LineErrors mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseSystemdFiles(t *testing.T) {
	longStr := strings.Repeat("ABCD", 1000)
	partStr := strings.Repeat("x", 1000) + strings.Repeat("abcde", 10)
	tests := []struct {
		name, contents string

		expected    string
		expectedErr error
	}{
		{
			name:     "trailing newline",
			contents: "[Section]\nsetting1=1\n",
			expected: "1",
		},
		{
			name:     "no trailing newline",
			contents: "[Section]\nsetting1=1",
			expected: "1",
		},
		{
			name:     "empty lines",
			contents: "\n\n\n\n[Section]\n\n\nsetting1=1",
			expected: "1",
		},
		{
			name:     "repeated settings",
			contents: "[Section]\n[Section]\nsetting1=1\nsetting1=    2 \t\nsetting1=    1\n",
			expected: "1",
		},
		{
			name:     "empty line breaks continuation",
			contents: "[Section]\n[Section]\nsetting1=1\nsetting1=2\\\n   \nsetting1=1\n",
			expected: "1",
		},
		{
			name:     "continuation",
			contents: "[Section]\nsetting1=1\\\n2\\\n3\n",
			expected: "1 2 3",
		},
		{
			name:     "continuation in comment",
			contents: "[Section]\n#hogehoge\\\nsetting1=1\\\n2\\\n3\n",
			expected: "1 2 3",
		},
		{
			name:     "comment in continuation",
			contents: "[Section]\nsetting1=1\\\n#hogehoge\\\n2\\\n3\n",
			expected: "1 2 3",
		},
		{
			name:     "whitespace before comment and key",
			contents: "[Section]\n   #hogehoge\\\n   setting1=1\\\n2\\\n3\n",
			expected: "1 2 3",
		},
		{
			name:     "whitespace before key and comment in continuation",
			contents: "[Section]\n   setting1=1\\\n   #hogehoge\\\n2\\\n3\n",
			expected: "1 2 3",
		},
		{
			name:     "extra trailing backslash",
			contents: "[Section]\nsetting1=1\\\n2\\\n3\\\n",
			expected: "1 2 3",
		},
		{
			name:     "escaped trailing backslashes",
			contents: "[Section]\nsetting1=1\\\\\\\n\\\\2\n",
			expected: `1\\ \\2`,
		},
		{
			name:     "long line",
			contents: "\n[Section]\n\nsetting1=" + longStr + "\n",
			expected: longStr,
		},
		{
			name:     "long line with continuation",
			contents: "[Section]\nsetting1=" + longStr + "\\\nfoobar",
			expected: longStr + " foobar",
		},
		{
			name:     "long line with continuation and extra trailing backslash",
			contents: "[Section]\nsetting1=" + longStr + "\\\nfoobar\\\n",
			expected: longStr + " foobar",
		},
		{
			name:        "too long line",
			contents:    "[Section]\nsetting1=" + strings.Repeat(partStr, 1000) + "\n",
			expectedErr: ErrLineTooLong,
		},
		{
			name:        "too long continuation",
			contents:    "[Section]\nsetting1=" + strings.Repeat(partStr+"\\\n", 1000) + "xxx",
			expectedErr: ErrContinuationLineTooLong,
		},
		{
			name:     "other sections",
			contents: "[Section]\nsetting1=2\n[NoWarnSection]\nsetting1=3\n[WarnSection]\nsetting1=3\n[X-Section]\nsetting1=3\n",
			expected: "2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := Parse(strings.NewReader(tt.contents))
			if !errors.Is(err, tt.expectedErr) {
				t.Fatalf("Parse() = _, %v; want %v", err, tt.expectedErr)
			}
			if err != nil {
				return
			}

			var actual string
			for _, n := range file.Children {
				section, ok := n.(*Section)
				if !ok || section.Name != "Section" {
					continue
				}

				for _, n := range section.Children {
					if entry, ok := n.(*Entry); ok {
						actual = entry.Value
					}
				}
			}
			if actual != tt.expected {
				t.Errorf("Last value = %q; want %q", actual, tt.expected)
			}
		})
	}
}
