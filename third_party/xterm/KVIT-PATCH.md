# Kvit's copy of xterm-go

This directory is a copy of github.com/gitpod-io/xterm-go at commit
`dae5128cb6b3` (2026-09-07, module version
`v0.0.0-20260907130418-dae5128cb6b3`), a Go port of xterm.js's headless core
under the MIT licence (`LICENSE`). It is kept here rather than used as a
dependency because the project is young — created in 2026-03, mostly
machine-written, with no releases — so kvit-term changes only when this copy
is changed on purpose.

Its tests run with the rest (`go test ./third_party/xterm`), and
`screen/vtdiff_test.go` compares the emulator with libvterm on 73 recorded
streams. Upstream's own formatting is kept, so `build.sh` leaves this
directory out of its gofmt check.

## Changes from upstream

Each is marked in the source with "Kvit's change" or "Kvit's addition".

1. **Current character widths** (`unicode.go`). Upstream uses xterm.js's
   Unicode 6 table, where every emoji is one column wide. The widths now come
   from the current Unicode data in `golang.org/x/text/width`: two columns for
   East Asian Wide and Fullwidth characters, which includes the emoji drawn
   as emoji by default; zero for combining and formatting marks and the Hangul
   vowel and final jamo; one otherwise. That is what wcwidth(3) answers in a
   current C library, so a shell measuring its own prompt agrees with the
   terminal. `unicode_test.go` expects the new width for its emoji case. With
   it, the emoji stream in the vtdiff set matches libvterm.
2. **Switching autowrap off and on** (`inputhandler.go`, `Print`). With
   autowrap off, upstream left the cursor waiting to wrap after the last
   column, so the first character written after autowrap came back on started
   a new line; xterm keeps the cursor on the last column and overwrites it.
   The vtdiff stream `wrap-off` found it and now matches libvterm. The cursor
   goes back to that column once the write is done, and a combining mark at
   the start of the next write joins the character there (`heldAtEnd`).
3. **`Buffer.Trimmed`** (`buffer.go`): how many lines have been removed from
   the top of a buffer's lines since it was made. With `YBase` it numbers a
   line from the first one ever written, which the shell integration needs to
   find a command's output after it has scrolled.
4. **`Terminal.SetScrollback`** (`terminal.go`, `bufferset.go`): upstream
   fixes the scrollback size when the buffers are made.
5. **`Terminal.Parser`** (`terminal.go`): access to the escape-sequence
   parser, for the fallback that hands every OSC command no handler claims to
   the application.
6. **The conformance test's import path** (`conformance_test.go`), which
   names this copy.
7. **Scrollback lines stored compactly** (`bufferline.go`, `bufferservice.go`,
   `buffer.go`). A line that scrolls off the screen, and every scrollback
   line after a resize, keeps only its cells up to the last one written
   (`BufferLine.Compact`); a cell past them reads as a null cell, and the
   first write stores the rest again. A line's two maps are allocated only
   when a cell needs an entry. The storage a compacted line gives up is
   reused for the next new line, so scrolling allocates no more than before.
   10,000 lines of recorded output take 7.1–7.9 MB at 80 to 200 columns,
   where they took 11.8–27.7 MB. `compact_test.go` feeds every recording,
   with resizes down to two columns between its parts, to a terminal that
   compacts and one that does not, and requires the same cells in both after
   every step.
8. **Narrowing a full scrollback** (`buffer.go`, `reflowSmaller`). When
   re-wrapping at a smaller width adds more lines than the buffer holds, the
   surplus falls off the top. xterm.js writes those lines to negative
   indexes, which JavaScript ignores; the port panicked. It happened resizing
   a terminal full of `git log` output to two columns, the kind of size a
   window's layout can give for a moment. The surplus is now skipped;
   `screen.TestNarrowingAFullScrollbackDoesNotLoseTheScreen` held it.
9. **Whole-screen reverse video** (`types.go`, `inputhandler_csi.go`):
   DECSCNM, mode 5 (`CSI ? 5 h` / `CSI ? 5 l`), with its DECRQM report.
   Upstream ignores it; libvterm tracks it through
   `VTERM_PROP_REVERSE` and never draws it. The copy tracks it the same way,
   and `screen.ReverseVideo` reports it while drawing nothing differently.
   `screen.TestWholeScreenReverseVideoIsTracked` holds it.
10. **`Terminal.HyperlinkURI`** (`terminal.go`): upstream keeps a cell's OSC 8
    address in a service nothing outside the package can read.
    `screen.TestAProgramCanMarkAnAddressAcrossRows` holds it.
11. **Cells outside a line** (`bufferline.go`: `outside`, `copyCell`,
    `word`). JavaScript ignores a write past the end of an array and reads
    `undefined` there, and xterm.js relies on both; Go panics. Writing such a
    cell now does nothing, and reading one gives a null cell.
12. **A combining mark past the last column** (`inputhandler.go`, `Print`).
    A zero-width character that follows a control or escape sequence is
    written to a cell of its own, and after a full row there is none. It
    joins the row's last character.
    `screen.TestAMarkAtTheRightEdgeJoinsTheLastCharacter` holds it and item 2.
13. **Resizing with odd contents** (`buffer.go`, `bufferreflow.go`). Three
    states made the port panic, then or at a later write: the first row kept
    continues one that is not kept and is empty; a buffer with little
    scrollback has fewer lines left than the screen has rows once they are
    wrapped at a smaller width; and narrowing left the first half of a wide
    character in the last column.
    `screen.TestNarrowingWithAnErasedRowAtTheTop`,
    `TestNarrowingWithoutAScrollbackKeepsEveryRow` and
    `TestWideningARowThatEndsInHalfACharacter` hold them.
14. **Limits on repeat counts** (`inputhandler_csi.go`, `count`). Inserting
    and deleting lines and scrolling (`CSI L`, `M`, `S`, `T`) repeat at most
    as often as the screen has rows, tabs (`I`, `Z`) as it has columns, and
    repeating a character (`b`) at most a screenful. Upstream repeats up to
    2,147,483,647 times.
    `screen.TestALargeNumberDoesNotHoldTheTerminalUp` holds it.
15. **Numbers past 32 bits** (`parser_params.go`, `AddDigit`): upstream
    limits a number after working it out in 32 bits, where it has already
    wrapped round. It is worked out in 64.
16. **`Terminal.KeepModes`** (`terminal.go`): gives a new terminal the modes
    of the one it replaces, for `screen` to go on with after a fault.

## Updating

Compare upstream's history since `dae5128cb6b3` with the list above, copy the
new files over this directory, reapply the changes, and run
`go test ./third_party/xterm ./screen`. A change in the vtdiff results is
either an improvement, whose entry in `knownDifferences` is removed, or a
regression.
