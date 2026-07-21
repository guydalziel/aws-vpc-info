package report

import "testing"

func TestColorizerDisabled(t *testing.T) {
	c := Colorizer{enabled: false}
	if got := c.bold("text"); got != "text" {
		t.Errorf("bold() = %q, want %q", got, "text")
	}
	if got := c.green("text"); got != "text" {
		t.Errorf("green() = %q, want %q", got, "text")
	}
}

func TestColorizerEnabled(t *testing.T) {
	c := Colorizer{enabled: true}
	if got, want := c.bold("text"), "\033[1mtext\033[0m"; got != want {
		t.Errorf("bold() = %q, want %q", got, want)
	}
	if got := c.wrap("32", ""); got != "" {
		t.Errorf("wrap on empty string = %q, want empty", got)
	}
}

func TestColorizerStatus(t *testing.T) {
	c := Colorizer{enabled: true}
	tests := []struct {
		status string
		code   string
	}{
		{"available", "32"},
		{"pending", "33"},
		{"failed", "31"},
		{"weird-state", "36"},
	}
	for _, tt := range tests {
		got := c.status(tt.status)
		want := "\033[" + tt.code + "m" + tt.status + "\033[0m"
		if got != want {
			t.Errorf("status(%q) = %q, want %q", tt.status, got, want)
		}
	}
}

func TestColorizerBool(t *testing.T) {
	c := Colorizer{enabled: true}
	if got, want := c.bool("true"), "\033[32mtrue\033[0m"; got != want {
		t.Errorf("bool(true) = %q, want %q", got, want)
	}
	if got, want := c.bool("false"), "\033[33mfalse\033[0m"; got != want {
		t.Errorf("bool(false) = %q, want %q", got, want)
	}
	if got, want := c.bool("other"), "other"; got != want {
		t.Errorf("bool(other) = %q, want %q", got, want)
	}
}

func TestVisibleLen(t *testing.T) {
	plain := "VPC ID"
	colored := "\033[1mVPC ID\033[0m"
	if got := visibleLen(plain); got != len(plain) {
		t.Errorf("visibleLen(plain) = %d, want %d", got, len(plain))
	}
	if got := visibleLen(colored); got != len(plain) {
		t.Errorf("visibleLen(colored) = %d, want %d", got, len(plain))
	}
}
