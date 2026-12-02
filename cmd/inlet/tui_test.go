package main

import (
	"bufio"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ynui/inlet/internal/client"
)

func TestReadInput(t *testing.T) {
	var keys string
	readInput(bufio.NewReader(strings.NewReader("cxz")), func(b byte) { keys += string(b) })
	if keys != "cxz" {
		t.Fatalf("keys = %q", keys)
	}
}

func headerOutput(t *testing.T, notice string) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	printConnectionHeader("https://x/abc", 3000, 4040, time.Second, "online", "", notice)
	w.Close()
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestHeaderShowsNotice(t *testing.T) {
	out := headerOutput(t, "✓ url copied")
	if !strings.Contains(out, "\033[90m✓ url copied\033[0m") {
		t.Fatalf("notice missing: %q", out)
	}
}

func TestClip(t *testing.T) {
	cases := []struct {
		in   string
		w    int
		want string
	}{
		{"abcdef", 0, "abcdef"},
		{"abcdef", 4, "abcd\033[0m"},
		{"\033[32mabcdef\033[0m", 3, "\033[32mabc\033[0m"},
		{"abc", 5, "abc"},
		{"➜abcdef", 2, "➜a\033[0m"},
	}
	for _, c := range cases {
		if got := clip(c.in, c.w); got != c.want {
			t.Errorf("clip(%q, %d) = %q, want %q", c.in, c.w, got, c.want)
		}
	}
}

func TestWrapANSI(t *testing.T) {
	got := wrapANSI("\033[1mabcdef\033[0m", 4)
	want := []string{"\033[1mabcd\033[0m", "\033[1mef\033[0m"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("wrapANSI = %q, want %q", got, want)
	}
	if got := wrapANSI("abc", 0); len(got) != 1 || got[0] != "abc" {
		t.Fatalf("wrapANSI with no width = %q", got)
	}
}

// fakeTerm fakes the terminal size for the duration of a test.
func fakeTerm(t *testing.T, w, h int) {
	t.Helper()
	oldSize, oldPane := termSize, paneStart
	termSize = func() (int, int) { return w, h }
	paneStart = 7
	t.Cleanup(func() { termSize = oldSize; paneStart = oldPane })
}

func TestHeaderWrapsInsteadOfCutting(t *testing.T) {
	fakeTerm(t, 40, 24)
	out := headerOutput(t, "")
	// The end of the local target only renders if the URL wrapped, not cut.
	if !strings.Contains(out, "3000") {
		t.Fatalf("url tail cut off: %q", out)
	}
	if paneStart <= 7 {
		t.Fatalf("pane did not move down for wrapped header: paneStart = %d", paneStart)
	}
}

func TestNarrowTerminalFits(t *testing.T) {
	fakeTerm(t, 40, 24)
	headerOutput(t, "✓ url copied")
	pane := requestView([]client.Event{{Path: strings.Repeat("/long", 20), Status: 200, Time: 12, Size: 10}}, 1, 1, 1, 1, 4, true)
	for _, line := range strings.Split(strings.TrimSuffix(pane, "\n"), "\n") {
		if clip(line, 40) != line {
			t.Fatalf("line wider than 40 cols: %q", line)
		}
	}
}

func TestShortTerminalShrinksPane(t *testing.T) {
	fakeTerm(t, 100, 12)
	// 12 rows - 9 leaves 3 event rows plus the 3 fixed pane lines: 12 total,
	// so the last row is written but not scrolled past.
	if got := strings.Count(requestView(nil, 0, 0, 0, 0, 0, true), "\n"); got != 5 {
		t.Fatalf("pane lines = %d, want 5", got)
	}
}
