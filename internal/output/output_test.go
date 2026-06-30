package output

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

type detailedError struct {
	msg    string
	detail string
}

func (e *detailedError) Error() string  { return e.msg }
func (e *detailedError) Detail() string { return e.detail }

func TestResultLine(t *testing.T) {
	var out, errBuf bytes.Buffer
	r := New(FormatLine, false, false, &out, &errBuf)
	if err := r.Result("posted: https://x.com/h/status/1", nil); err != nil {
		t.Fatalf("Result: %v", err)
	}
	if got, want := out.String(), "posted: https://x.com/h/status/1\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if errBuf.Len() != 0 {
		t.Errorf("stderr = %q, want empty", errBuf.String())
	}
}

func TestResultLineQuietSuppresses(t *testing.T) {
	var out, errBuf bytes.Buffer
	r := New(FormatLine, true, false, &out, &errBuf)
	if err := r.Result("posted: x", nil); err != nil {
		t.Fatalf("Result: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want empty under quiet", out.String())
	}
}

func TestResultJSONByteIdentical(t *testing.T) {
	cases := map[string][]byte{
		"compact":          []byte(`{"id":"1","text":"hi"}`),
		"embedded newls":   []byte("{\n  \"id\": \"1\"\n}"),
		"already trailing": []byte("{\"id\":\"1\"}\n"),
		"empty":            {},
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			r := New(FormatJSON, false, false, &out, &errBuf)
			if err := r.Result("ignored line", raw); err != nil {
				t.Fatalf("Result: %v", err)
			}
			if !bytes.Equal(out.Bytes(), raw) {
				t.Errorf("stdout = %q, want byte-identical %q", out.Bytes(), raw)
			}
			if errBuf.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errBuf.String())
			}
		})
	}
}

func TestResultJSONNotSuppressedByQuiet(t *testing.T) {
	raw := []byte(`{"id":"1"}`)
	var out, errBuf bytes.Buffer
	r := New(FormatJSON, true, false, &out, &errBuf)
	if err := r.Result("", raw); err != nil {
		t.Fatalf("Result: %v", err)
	}
	if !bytes.Equal(out.Bytes(), raw) {
		t.Errorf("stdout = %q, want %q (requested data must survive -q)", out.Bytes(), raw)
	}
}

func TestErrorToStderrEvenWhenQuiet(t *testing.T) {
	var out, errBuf bytes.Buffer
	r := New(FormatLine, true, false, &out, &errBuf)
	r.Error(errors.New("boom"))
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want empty", out.String())
	}
	if got, want := errBuf.String(), "error: boom\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestErrorNil(t *testing.T) {
	var out, errBuf bytes.Buffer
	r := New(FormatLine, false, false, &out, &errBuf)
	r.Error(nil)
	if errBuf.Len() != 0 || out.Len() != 0 {
		t.Errorf("nil error produced output: stdout=%q stderr=%q", out.String(), errBuf.String())
	}
}

func TestErrorVerboseAppendsDetail(t *testing.T) {
	wrapped := fmt.Errorf("request failed: %w", &detailedError{msg: "status 401", detail: "raw body"})
	t.Run("verbose appends", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		r := New(FormatLine, false, true, &out, &errBuf)
		r.Error(wrapped)
		if got, want := errBuf.String(), "error: request failed: status 401\nraw body\n"; got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})
	t.Run("non-verbose omits detail", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		r := New(FormatLine, false, false, &out, &errBuf)
		r.Error(wrapped)
		if strings.Contains(errBuf.String(), "raw body") {
			t.Errorf("stderr = %q, must not include detail without verbose", errBuf.String())
		}
	})
}

func TestConfirmCore(t *testing.T) {
	tests := []struct {
		name       string
		assumeYes  bool
		isTTY      bool
		input      string
		want       bool
		wantPrompt bool
	}{
		{name: "assumeYes skips prompt", assumeYes: true, isTTY: true, input: "n\n", want: true, wantPrompt: false},
		{name: "non-tty refuses safely", assumeYes: false, isTTY: false, input: "", want: false, wantPrompt: false},
		{name: "tty y accepts", isTTY: true, input: "y\n", want: true, wantPrompt: true},
		{name: "tty yes accepts", isTTY: true, input: "yes\n", want: true, wantPrompt: true},
		{name: "tty uppercase Y accepts", isTTY: true, input: "Y\n", want: true, wantPrompt: true},
		{name: "tty n refuses", isTTY: true, input: "n\n", want: false, wantPrompt: true},
		{name: "tty empty refuses", isTTY: true, input: "\n", want: false, wantPrompt: true},
		{name: "tty eof refuses", isTTY: true, input: "", want: false, wantPrompt: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var prompt bytes.Buffer
			got, err := confirmCore("delete?", tt.assumeYes, tt.isTTY, strings.NewReader(tt.input), &prompt)
			if err != nil {
				t.Fatalf("confirmCore: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			if (prompt.Len() > 0) != tt.wantPrompt {
				t.Errorf("prompt written = %v, want %v (got %q)", prompt.Len() > 0, tt.wantPrompt, prompt.String())
			}
		})
	}
}

func TestConfirmNonTTYFile(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer func() { _ = pr.Close() }()
	defer func() { _ = pw.Close() }()

	got, err := Confirm("delete?", false, pr)
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if got {
		t.Error("Confirm on non-tty pipe with no --yes must refuse")
	}
}

func TestConfirmAssumeYesNilFile(t *testing.T) {
	got, err := Confirm("delete?", true, nil)
	if err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if !got {
		t.Error("assumeYes must return true regardless of input")
	}
}
