package main

import (
	"bytes"
	"flag"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Every registered flag must appear in the help text as an option.
func TestUsageDocumentsEveryFlag(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	defineFlags(fs, &cliOptions{}, &serverFlags{})
	body := usageBody()

	fs.VisitAll(func(f *flag.Flag) {
		re := regexp.MustCompile(`(?m)(^|[\s,])-` + regexp.QuoteMeta(f.Name) + `([\s,]|$)`)
		if !re.MatchString(body) {
			t.Errorf("flag -%s is not documented in the help text", f.Name)
		}
	})
}

// Descriptions must start in one column, and continuation lines must line up
// under them.
func TestUsageAlignment(t *testing.T) {
	_, options, ok := strings.Cut(usageBody(), "Where the options are:\n")
	if !ok {
		t.Fatal("options header not found")
	}
	options, _, _ = strings.Cut(options, "\nExit codes:")

	for _, line := range strings.Split(strings.TrimRight(options, "\n"), "\n") {
		trimmed := strings.TrimLeft(line, " ")
		indent := len(line) - len(trimmed)
		if strings.HasPrefix(trimmed, "-") && indent < descIndex {
			if len(line) < descIndex || line[flagWidth:flagWidth+2] != "- " {
				t.Errorf("option line is not aligned: %q", line)
			}
			continue
		}
		if indent != descIndex {
			t.Errorf("continuation line is not aligned: %q", line)
		}
	}
}

// Every command in the examples must use flags that exist.
func TestExamplesUseKnownFlags(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	defineFlags(fs, &cliOptions{}, &serverFlags{})

	commands := 0
	for _, line := range strings.Split(examples, "\n") {
		if !strings.HasPrefix(line, "$ "+me+" ") {
			continue
		}
		commands++
		// Stop at a pipe or a shell operator: what follows is not ours.
		command, _, _ := strings.Cut(line, "|")
		for _, field := range strings.Fields(command) {
			if !strings.HasPrefix(field, "-") {
				continue
			}
			name := strings.TrimLeft(field, "-")
			if fs.Lookup(name) == nil {
				t.Errorf("example uses unknown flag %q in: %s", field, strings.TrimSpace(line))
			}
		}
	}
	if commands < 10 {
		t.Errorf("found only %d example commands, the parser may be wrong", commands)
	}
}

func TestPrintExamples(t *testing.T) {
	var buf bytes.Buffer
	printExamples(&buf)
	out := buf.String()
	for _, want := range []string{"Examples", "Check one host", "-all", "-server"} {
		if !strings.Contains(out, want) {
			t.Errorf("examples output is missing %q", want)
		}
	}
}

func TestPrintUsageHeader(t *testing.T) {
	var buf bytes.Buffer
	printUsage(&buf)
	out := buf.String()
	for _, want := range []string{
		" Version: @($) " + me + " " + version + "\n",
		" " + projectURL + "\n",
		" Compiled with go version: go",
		" " + me + " [options] target [target ...]\n",
		"Where the options are:\n",
		"Exit codes:\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("usage output is missing %q", want)
		}
	}
}

func TestUsageDefaultsFromConstants(t *testing.T) {
	body := usageBody()
	for _, want := range []string{
		"Default is 10s",
		"Default is 127.0.0.1",
		"Default is 8080",
		"Default is 30m",
		"Default is 443,8443",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("help text is missing %q", want)
		}
	}
}

func TestShortDuration(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{30 * time.Minute, "30m"},
		{2 * time.Hour, "2h"},
		{90 * time.Second, "1m30s"},
		{45 * time.Second, "45s"},
	}
	for _, tt := range tests {
		if got := shortDuration(tt.in); got != tt.want {
			t.Errorf("shortDuration(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
