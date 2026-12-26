package systemdconf

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestMarshalFile(t *testing.T) {
	unmarshal, err := os.ReadFile("testdata/unmarshal.conf")
	if err != nil {
		t.Fatal(err)
	}
	marshal, err := os.ReadFile("testdata/marshal.conf")
	if err != nil {
		t.Fatal(err)
	}
	var s fileTest
	err = Unmarshal(unmarshal, &s)
	if err != nil {
		t.Fatalf("Unmarshal() = %v; want nil", err)
	}
	b, err := Marshal(s)
	if err != nil {
		t.Fatalf("Marshal() = %v; want nil", err)
	}
	if diff := cmp.Diff(marshal, b); diff != "" {
		t.Errorf("Marshal() mismatch (-want +got):\n%s", diff)
	}
}

func TestMarshalShouldFail(t *testing.T) {
	tests := []struct {
		name, expected string
		v              any
	}{
		{
			name:     "nil",
			expected: "expected value, got nil",
			v:        nil,
		},
		{
			name:     "non-struct file",
			expected: "expected struct, got bool",
			v:        true,
		},
		{
			name:     "non-struct/slice/array section",
			expected: "expected struct, slice, or array, got int",
			v: struct {
				Section1 struct {
					Entry *string
				}
				Section2 int
			}{},
		},
		{
			name:     "line break in entry",
			expected: `line break in value of "Key"`,
			v: struct {
				Section struct {
					Key string
				}
			}{
				Section: struct {
					Key string
				}{
					Key: "a\nB=c",
				},
			},
		},
		{
			name:     "non-struct array section",
			expected: "expected struct, got int",
			v: struct {
				Section []int
			}{Section: []int{1, 2}},
		},
		{
			name:     "duplicated entry names",
			expected: "conflicts with field struct",
			v: struct {
				Section1 struct {
					Entry       string
					Duplicated1 string `systemd:"Entry"`
					Duplicated2 string `systemd:"Entry"`
				}
			}{},
		},
		{
			name:     "unsupported entry type",
			expected: "unsupported type",
			v: struct {
				Section1 struct {
					Entry string
				}
				Section2 struct {
					Entry int
				}
			}{},
		},
		{
			name:     "unsupported entry slice type",
			expected: "unsupported type",
			v: struct {
				Section1 struct {
					Entry string
				}
				Section2 struct {
					Entry []int
				}
			}{
				Section2: struct {
					Entry []int
				}{
					Entry: []int{0},
				},
			},
		},
	}
	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			_, err := Marshal(td.v)
			if err == nil || !strings.Contains(err.Error(), td.expected) {
				t.Errorf("Marshal() = _, %v; does not contain %s", err, td.expected)
			}
		})
	}
}

type ptrMarshalType string

func (m *ptrMarshalType) MarshalSystemd() (Value, error) {
	return Value{"pointer: " + string(*m)}, nil
}

func TestMarshalWithMarshaler(t *testing.T) {
	type file struct {
		Section struct {
			Key1 marshalType
			Key2 ptrMarshalType
			Key3 *ptrMarshalType
			Key4 Marshaler
			Key5 *ptrMarshalType
		}
	}
	key := ptrMarshalType("ok")
	var f file
	f.Section.Key1 = "ok"
	f.Section.Key2 = key
	f.Section.Key3 = &key
	f.Section.Key4 = &key
	expected := `[Section]
Key1=success: ok
Key2=pointer: ok
Key3=pointer: ok
Key4=pointer: ok
`
	tests := []struct {
		name string
		v    any
	}{
		{
			name: "addressable",
			v:    &f,
		},
		{
			name: "not addressable",
			v:    f,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := Marshal(tt.v)
			if err != nil {
				t.Fatalf("Marshal() = _, %v; want nil", err)
			}
			if diff := cmp.Diff(expected, string(b)); diff != "" {
				t.Errorf("Marshal() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMarshalShouldFailOnMarshalerError(t *testing.T) {
	s := marshalTest{
		Section: struct {
			Key marshalType
		}{
			Key: "fail",
		},
	}
	_, err := Marshal(s)
	if err == nil {
		t.Errorf("Marshal() = nil; want non-nil")
	}
}
