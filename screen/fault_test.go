package screen

// Output no program means to write — a binary file shown by cat, a mark where
// no character precedes it, a number of a billion — costs at most what the
// screen shows.

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// faults fails the test at each fault the emulator reports.
func faults(t *testing.T, s *Screen) {
	s.OnFault = func(message string) {
		t.Helper()
		t.Errorf("the emulator failed: %s", message)
	}
}

func TestAMarkAtTheRightEdgeJoinsTheLastCharacter(t *testing.T) {
	// A control or escape sequence between a character and its mark keeps
	// them from joining, and past the last column the mark has no cell.
	for _, c := range []struct{ name, text, last string }{
		{"after a colour", "abcdefgh\x1b[0m\ufe0f", "h\ufe0f"},
		{"several marks", "abcdefgh\x1b[0m\u0301\u0302", "h\u0301\u0302"},
		{"after a wide character", "abcdef日\x1b[0m\ufe0f", "日\ufe0f"},
		{"with autowrap off, in one write", "\x1b[?7labcdefghe\u0301", "e\u0301"},
	} {
		s := New(8, 3)
		faults(t, s)
		feed(s, c.text)
		cell := s.Cell(0, 7)
		if cell.Width == 0 {
			cell = s.Cell(0, 6)
		}
		if cell.Text() != c.last {
			t.Errorf("%s: the last cell is %q, want %q", c.name, cell.Text(), c.last)
		}
		feed(s, "\x1b[?7hz")
	}
	// With autowrap off the cursor stays on the last column, where a mark
	// that comes in the next read still belongs to the character there.
	s := New(2, 1)
	faults(t, s)
	feed(s, "\r\u0301\x1b[?7lab")
	feed(s, "\u0301")
	if got := s.Cell(0, 1).Text(); got != "b\u0301" {
		t.Errorf("a mark in the next read left %q in the last cell", got)
	}
}

func TestNarrowingWithAnErasedRowAtTheTop(t *testing.T) {
	// The first row kept continues one that is not, and is empty.
	s := New(4, 2)
	faults(t, s)
	s.SetScrollbackLimit(0)
	feed(s, "aaaabbbb\r\ncc\x1b[H\x1b[4X\x1b[2;3H")
	s.SetSize(3, 2)
	if got := rowText(s, 1); got != "cc" {
		t.Errorf("the row below reads %q", got)
	}
}

func TestNarrowingWithoutAScrollbackKeepsEveryRow(t *testing.T) {
	// Wrapped at the smaller width the lines are more than are kept, and the
	// screen moved down past the last of them.
	s := New(6, 5)
	faults(t, s)
	s.SetScrollbackLimit(0)
	feed(s, "abcdefghijkl\r\nx")
	s.SetSize(2, 4)
	if got, want := s.Text(0, 3), "ghijkl\nx"; got != want {
		t.Errorf("the screen reads %q, want %q", got, want)
	}
	feed(s, "+")
	if got := rowText(s, 3); got != "x+" {
		t.Errorf("the row the cursor was on reads %q", got)
	}
}

func TestWideningARowThatEndsInHalfACharacter(t *testing.T) {
	// The row the cursor is on is cut when the screen is narrowed, not
	// wrapped, which can leave the first half of a wide character at its end.
	s := New(4, 3)
	faults(t, s)
	feed(s, "abcd日日")
	s.SetSize(3, 3)
	feed(s, "\r\n")
	s.SetSize(4, 3)
	if got, want := s.Text(0, 1), "abc 日日"; got != want {
		t.Errorf("the rows read %q, want %q", got, want)
	}
}

func TestALargeNumberDoesNotHoldTheTerminalUp(t *testing.T) {
	const largest = 2147483647
	done := make(chan string)
	for _, final := range []string{"L", "M", "S", "T", "^", "b", "I", "Z", "@", "P", "X", " @", " A", "'}", "'~",
		"A", "B", "C", "D", "E", "F", "G", "H", "`", "a", "d", "e", "f"} {
		go func() {
			s := New(120, 40)
			faults(t, s)
			feed(s, "one\r\ntwo\r\nthree\x1b[2;2H")
			feed(s, fmt.Sprintf("\x1b[%d%s", largest, final))
			done <- ""
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("CSI %d %s was still running after 5 seconds", largest, final)
		}
	}
}

func TestLargeCountsDoWhatTheyAreAskedTo(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"lines inserted", "one\r\ntwo\r\nthree\x1b[2;1H\x1b[99L", "one\n\n"},
		{"lines deleted", "one\r\ntwo\r\nthree\x1b[2;1H\x1b[99M", "one\n\n"},
		{"scrolled up", "one\r\ntwo\r\nthree\x1b[99S", "\n\n"},
		{"tabs", "\x1b[99Ix", "         x\n\n"},
		// A repeated character wraps, so it can fill more than a row.
		{"a character repeated past the row", "x\x1b[11b", "xxxxxxxxxxxx\n"},
		// One more than fits in 32 bits, and then two.
		{"a number past 32 bits", "\x1b[4294967298Cx", "         x\n\n"},
	} {
		s := New(10, 3)
		faults(t, s)
		feed(s, c.text)
		if got := s.Text(0, 2); got != c.want {
			t.Errorf("%s: the screen reads %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAFaultClearsTheScreenAndReadsOn(t *testing.T) {
	s := New(70, 4)
	out := written(s)
	var reported []string
	s.OnFault = func(message string) { reported = append(reported, message) }
	numbered := s.Renumbered()
	feed(s, "\x1b[?2004h\x1b[?1000h\x1b[?1049h")
	feed(s, strings.Repeat("line\r\n", 20))
	// A fault anywhere while bytes are read, here in what is called for a
	// title.
	s.OnTitle = func(string) { panic("no such cell") }
	feed(s, "before\x1b]2;title\x07after")
	s.OnTitle = nil
	if len(reported) != 1 || !strings.Contains(reported[0], "no such cell") || !strings.Contains(reported[0], "fault_test.go") {
		t.Fatalf("reported %q", reported)
	}
	if got := s.Text(0, 3); got != strings.TrimSuffix(faultNotice, "\r\n")+"\n\n\n" {
		t.Errorf("the screen reads %q", got)
	}
	if s.Renumbered() == numbered {
		t.Error("the rows are numbered as before, though they are new ones")
	}
	// The program in the terminal set these and does not know they could go.
	if !s.BracketedPaste() || s.MouseTracking() != MouseClick || !s.AlternateScreen() {
		t.Error("the modes the program set are gone")
	}
	feed(s, "\x1b[31mand on\x1b[6n")
	if got := rowText(s, 1); got != "and on" {
		t.Errorf("the next output reads %q", got)
	}
	if out.String() != "\x1b[2;7R" {
		t.Errorf("answered %q", out.String())
	}
	s.SetSize(30, 6)
	if s.Columns() != 30 || s.Rows() != 6 || len(reported) != 1 {
		t.Errorf("resized to %d × %d with %d faults", s.Columns(), s.Rows(), len(reported))
	}
}

// TestRandomOutput feeds output made at random, at sizes from two columns up
// and with resizes in between, and requires that the emulator never fails.
// It found every fault above. The seeds are fixed, so that it says the same
// each time.
func TestRandomOutput(t *testing.T) {
	pieces := []string{"a", "hello world ", "\u0301", "\ufe0f", "\u200d", "日本", "👨‍👩‍👧", "⚠️", "\r", "\n", "\r\n", "\b", "\t",
		"\x1b[K", "\x1b[1K", "\x1b[2J", "\x1b[J", "\x1b[0m", "\x1b[31m", "\x1b[4:3;58:2::1:2:3m", "\x1b[H",
		"\x1b[?1049h", "\x1b[?1049l", "\x1b[?47h", "\x1b[?47l", "\x1b[?7l", "\x1b[?7h", "\x1b[4h", "\x1b[4l", "\x1b7", "\x1b8",
		"\x1bM", "\x1bD", "\x1bE", "\x1bc", "\x1b[!p", "\x1b[3J", "\x1b[?6h", "\x1b[?6l", "\x1b(0", "\x1b(B", "\x1b#8", "\x1bH",
		"\x1b[g", "\x1b[3g", "\x1b[s", "\x1b[u", "\x1b[?45h", "\x1b[20h", "\x1b[1\"q", "\x1b[?K", "\x1b[?2J", "\x1b[>4;2m",
		"\x1b[>1u", "\x1b[<9u", "\x1b[=3;2u", "\x1b[22t", "\x1b[23t", "\x1bP$qm\x1b\\", "\x1bP$q", "\x1b_G", "\x1b]4;1;?\x07",
		"\x1b]8;;http://a\x1b\\", "\x1b]8;;\x1b\\", "\x1b]8;id=1;http://b\x07", "\x1b]2;title", "\x07", "\x18", "\x00", "\xff", "\xe2\x82"}
	const finals = "ABCDEFGHIJKLMPSTXZ@`abdefgmnrsu^"
	number := func(r *rand.Rand) int {
		if r.Intn(20) == 0 {
			return r.Intn(1 << 40)
		}
		return r.Intn(30)
	}
	piece := func(r *rand.Rand) string {
		switch r.Intn(8) {
		case 0:
			return fmt.Sprintf("\x1b[%d%c", number(r), finals[r.Intn(len(finals))])
		case 1:
			return fmt.Sprintf("\x1b[%d;%d%c", number(r), number(r), finals[r.Intn(len(finals))])
		case 2:
			return fmt.Sprintf("\x1b[%d%s", number(r), []string{" @", " A", "'}", "'~", " q", "$p"}[r.Intn(6)])
		case 3:
			// Bytes of any value, as a binary file has, escapes among them.
			b := make([]byte, r.Intn(40))
			for i := range b {
				if b[i] = byte(r.Intn(256)); r.Intn(8) == 0 {
					b[i] = 0x1b
				}
			}
			return string(b)
		}
		return pieces[r.Intn(len(pieces))]
	}
	palette := DefaultPalette()
	for _, sizes := range []struct {
		name          string
		columns, rows int
		seeds, steps  int
	}{
		{"tiny", 5, 3, 1200, 100},
		{"small", 24, 9, 600, 150},
		{"usual", 200, 60, 60, 300},
	} {
		t.Run(sizes.name, func(t *testing.T) {
			t.Parallel()
			for seed := range sizes.seeds {
				r := rand.New(rand.NewSource(int64(seed)))
				s := New(2+r.Intn(sizes.columns), 1+r.Intn(sizes.rows))
				s.Colors = &palette
				var steps []string
				failed := ""
				s.OnFault = func(message string) { failed = message }
				s.SetScrollbackLimit(r.Intn(3 * sizes.rows))
				for i := 0; i < sizes.steps && failed == ""; i++ {
					if r.Intn(10) == 0 {
						columns, rows := 1+r.Intn(sizes.columns+2), 1+r.Intn(sizes.rows+2)
						steps = append(steps, fmt.Sprintf("<%d×%d>", columns, rows))
						s.SetSize(columns, rows)
					} else {
						p := piece(r)
						steps = append(steps, p)
						s.Feed([]byte(p))
					}
				}
				// What is left can be read back.
				s.Text(-s.ScrollbackCount(), s.Rows()-1)
				if failed != "" {
					t.Fatalf("seed %d, after %q: %s", seed, steps[max(0, len(steps)-12):], failed)
				}
			}
		})
	}
}
