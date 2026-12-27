package ast

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFprintComplexFile(t *testing.T) {
	b, err := os.ReadFile("testdata/complex.conf")
	if err != nil {
		t.Fatal(err)
	}
	file, err := Parse(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("Parse() = _, %v; want nil", err)
	}
	var buf bytes.Buffer
	err = Fprint(&buf, file)
	if err != nil {
		t.Fatalf("Fprint() = %v; want nil", err)
	}
	expected := `[Section A]
KeyOne=value 1
KeyTwo=value 2
# a comment
.include=/usr/lib/systemd/system/httpd.service

[Section B]
Setting="something" "some thing" "…"
KeyTwo=value 2         value 2 continued

[Section C]
KeyThree=value 2        value 2 continued        continued 3
# this line is ignored\
; this line is ignored too
;      test
`
	if diff := cmp.Diff(expected, buf.String()); diff != "" {
		t.Errorf("Fprint() mismatch (-want +got):\n%s", diff)
	}
}

func TestFprint(t *testing.T) {
	simpleFile := &File{
		Children: Children{
			&Section{
				Name: "Section",
				Children: Children{
					&Entry{
						Key:   "Key",
						Value: "Value 123456789",
					},
				},
			},
		},
	}
	longValue := "/bin/echo " + strings.Repeat("x", 250) + ` "y  z" ; /bin/true`
	tests := []struct {
		name    string
		printer Printer
		file    *File

		expected string
	}{
		{
			name:     "nil",
			expected: "",
		},
		{
			name:     "Newline",
			printer:  Printer{Newline: "\r\n"},
			file:     simpleFile,
			expected: "[Section]\r\nKey=Value 123456789\r\n",
		},
		{
			name:    "KeyValueDelimiter",
			printer: Printer{KeyValueDelimiter: " = "},
			file:    simpleFile,
			expected: `[Section]
Key = Value 123456789
`,
		},
		{
			name: "long value",
			file: &File{
				Children: Children{
					&Section{
						Name: "Section",
						Children: Children{
							&Entry{
								Key:   "Key",
								Value: longValue,
							},
						},
					},
				},
			},
			expected: "[Section]\nKey=" + longValue + "\n",
		},
		{
			name: "trailing backslash",
			file: &File{
				Children: Children{
					&Section{
						Name: "Section",
						Children: Children{
							&Entry{
								Key:   "Key",
								Value: `a\`,
							},
							&Entry{
								Key:   "Key",
								Value: `b\\`,
							},
						},
					},
				},
			},
			expected: "[Section]\nKey=a\\ \nKey=b\\\\\n",
		},
		{
			name: "whitespace in section name",
			file: &File{
				Children: Children{
					&Section{
						Name: " Section ",
						Children: Children{
							&Entry{
								Key:   "Key",
								Value: "a",
							},
						},
					},
				},
			},
			expected: "[ Section ]\nKey=a\n",
		},
	}
	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := td.printer.Fprint(&buf, td.file); err != nil {
				t.Fatalf("Printer.Fprint() = %v; want nil", err)
			}
			if diff := cmp.Diff(td.expected, buf.String()); diff != "" {
				t.Errorf("Printer.Fprint() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFprintShouldFail(t *testing.T) {
	tests := []struct {
		name     string
		node     Node
		expected string
	}{
		{
			name: "line feed in value",
			node: &Entry{
				Key:   "K",
				Value: "a\nB=c",
			},
			expected: `line break in value of "K"`,
		},
		{
			name: "carriage return in value",
			node: &Entry{
				Key:   "K",
				Value: "a\rB=c",
			},
			expected: `line break in value of "K"`,
		},
		{
			name: "NUL in value",
			node: &Entry{
				Key:   "K",
				Value: "a\x00B=c",
			},
			expected: `line break in value of "K"`,
		},
		{
			name:     "empty key",
			node:     &Entry{Value: "a"},
			expected: `invalid key name ""`,
		},
		{
			name:     "line feed in key",
			node:     &Entry{Key: "A=b\nK"},
			expected: `invalid key name "A=b\nK"`,
		},
		{
			name:     "= in key",
			node:     &Entry{Key: "A=K"},
			expected: `invalid key name "A=K"`,
		},
		{
			name:     "comment in key",
			node:     &Entry{Key: "#K"},
			expected: `invalid key name "#K"`,
		},
		{
			name:     "line feed in section",
			node:     &Section{Name: "A]\nB=c\n[D"},
			expected: `invalid section name "A]\nB=c\n[D"`,
		},
		{
			name:     "line feed in comment",
			node:     &Comment{Text: "# a\nB=c"},
			expected: `line break in comment "# a\nB=c"`,
		},
		{
			name:     "comment without prefix",
			node:     &Comment{Text: "B=c"},
			expected: `missing # or ; in comment "B=c"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Fprint(io.Discard, tt.node)
			if err == nil || err.Error() != tt.expected {
				t.Errorf("Fprint() = %v; want %s", err, tt.expected)
			}
		})
	}
}
