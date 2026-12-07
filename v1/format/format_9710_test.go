package format

import (
	"bytes"
	"strings"
	"testing"
)

func TestTemplateStringFmtPreservesBackslashBeforeBrace(t *testing.T) {
	cases := []struct {
		name string
		in   string
		// substr that must appear in formatted output (canonical escape form)
		wantContain string
		// substr that indicates the bug (lost backslash)
		bugSubstr string
	}{
		{
			name: "multiline",
			// Rego: msg := $`C:\\{x}`  — value C:\{x}
			in:          "package test\n\nx := \"v\"\n\nmsg := $`C:\\\\{x}`\n",
			wantContain: "$`C:\\\\\\{x}`", // canonical $`C:\\\{x}`
			bugSubstr:   "$`C:\\{x}`",     // lost backslash
		},
		{
			name: "singleline",
			// Rego: msg := $"a\\\{b"  — value a\{b
			in:          "package test\n\nmsg := $\"a\\\\\\{b\"\n",
			wantContain: "$\"a\\\\\\{b\"", // keep $"a\\\{b"
			bugSubstr:   "$\"a\\\\{b\"",   // lost backslash -> invalid
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := Source(tc.name+".rego", []byte(tc.in))
			if err != nil {
				t.Fatalf("format: %v\nin=%q", err, tc.in)
			}
			t.Logf("in=%q\nout=%q", tc.in, out)

			if tc.bugSubstr != "" && bytes.Contains(out, []byte(tc.bugSubstr)) && !bytes.Contains(out, []byte(tc.wantContain)) {
				t.Fatalf("lost backslash before brace:\n%s", out)
			}
			if tc.wantContain != "" && !bytes.Contains(out, []byte(tc.wantContain)) {
				t.Fatalf("expected formatted output to contain %q, got:\n%s", tc.wantContain, out)
			}

			// Round-trip: formatted result must still format/parse.
			out2, err2 := Source(tc.name+".rego", out)
			if err2 != nil {
				t.Fatalf("formatted result invalid: %v\n%s", err2, out)
			}
			if strings.Contains(string(out2), tc.bugSubstr) && !strings.Contains(string(out2), tc.wantContain) {
				t.Fatalf("second format lost backslash:\n%s", out2)
			}
		})
	}
}
