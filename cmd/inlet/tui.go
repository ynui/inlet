package main

import (
	"bufio"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"
)

// rawInput asks stty for unbuffered, unechoed input so single keys arrive
// immediately. It returns a restore func that is a no-op when stdin is not a
// terminal. ISIG is left alone so Ctrl-C still quits.
func rawInput() func() {
	saved, err := stty("-g")
	if err != nil {
		return func() {}
	}
	if _, err := stty(saved, "-icanon", "-echo"); err != nil {
		return func() {}
	}
	return func() { stty(saved) }
}

func stty(args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// termSize returns the terminal's columns and rows, or (0, 0) when they cannot
// be read (no tty, tests), in which case callers fall back to defaults.
var termSize = func() (int, int) {
	out, err := stty("size")
	if err != nil {
		return 0, 0
	}
	f := strings.Fields(out)
	if len(f) != 2 {
		return 0, 0
	}
	h, herr := strconv.Atoi(f[0])
	w, werr := strconv.Atoi(f[1])
	if herr != nil || werr != nil || w < 20 || h < 3 {
		return 0, 0
	}
	return w, h
}

// clip truncates s to w visible columns, passing ANSI escapes through
// untouched so colors survive. w <= 0 means no clipping.
func clip(s string, w int) string {
	if w <= 0 {
		return s
	}
	var b strings.Builder
	cols := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		if cols+1 > w {
			break
		}
		// ponytail: rune = 1 column; wide CJK/emoji may still wrap.
		b.WriteString(s[i : i+size])
		cols++
		i += size
	}
	if b.Len() < len(s) {
		b.WriteString("\033[0m")
	}
	return b.String()
}

// wrapANSI splits s into chunks of at most w visible columns, carrying the
// active SGR color across the break so wrapped text keeps its style. w <= 0
// returns s untouched.
func wrapANSI(s string, w int) []string {
	if w <= 0 {
		return []string{s}
	}
	var lines []string
	var cur strings.Builder
	cols := 0
	active := ""
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !(s[j] >= 0x40 && s[j] <= 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			seq := s[i:j]
			if strings.HasSuffix(seq, "m") {
				if seq == "\033[0m" {
					active = ""
				} else {
					active = seq
				}
			}
			cur.WriteString(seq)
			i = j
			continue
		}
		if cols == w {
			cur.WriteString("\033[0m")
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(active)
			cols = 0
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		// ponytail: rune = 1 column; wide CJK/emoji may still wrap.
		cur.WriteString(s[i : i+size])
		cols++
		i += size
	}
	lines = append(lines, cur.String())
	return lines
}

// readInput dispatches single keypresses until r closes.
func readInput(r *bufio.Reader, onKey func(byte)) {
	for {
		b, err := r.ReadByte()
		if err != nil {
			return
		}
		onKey(b)
	}
}

func copyClipboard(s string) error {
	var tools [][]string
	switch runtime.GOOS {
	case "darwin":
		tools = [][]string{{"pbcopy"}}
	default:
		tools = [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "-ib"}}
	}
	for _, t := range tools {
		cmd := exec.Command(t[0], t[1:]...)
		cmd.Stdin = strings.NewReader(s)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	return exec.ErrNotFound
}
