package screen

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/kvit-s/kvit-term/third_party/xterm"
)

// Modifiers are the modifier keys held with a key, a character or a mouse
// report.
type Modifiers uint8

// The modifiers a terminal can report.
const (
	Shift Modifiers = 1 << iota
	Alt
	Ctrl
)

// Key is a key that sends a sequence of its own rather than a character.
type Key uint8

// The keys with sequences of their own.
const (
	KeyNone Key = iota
	KeyEnter
	KeyTab
	KeyBackspace
	KeyEscape
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyInsert
	KeyDelete
	KeyHome
	KeyEnd
	KeyPageUp
	KeyPageDown
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
)

// How a key's sequence is formed. The table and the rules below are
// libvterm's (keyboard.c), so a program gets the bytes a terminal built on
// libvterm sends it, with one difference: the extended form, CSI number;mod u,
// which libvterm sends for Shift+Return, Ctrl+Backspace, Ctrl+I and others
// without being asked, is sent only once a program has asked for it. A shell
// has not, and types the end of it (";2u") at the prompt.
type keyKind uint8

const (
	keyLiteral   keyKind = iota // one byte, or with Shift or Ctrl what literal says
	keyTab                      // a tab, or CSI Z with Shift
	keyEnter                    // a carriage return
	keySS3                      // SS3 letter, or the CSI form with modifiers
	keyCSI                      // CSI letter, or CSI 1;mod letter
	keyCSICursor                // SS3 in application cursor mode, CSI otherwise
	keyCSINum                   // CSI n ~, or CSI n;mod ~
)

type keyCode struct {
	kind    keyKind
	literal byte
	number  int
}

var keyCodes = map[Key]keyCode{
	KeyEnter:     {keyEnter, '\r', 0},
	KeyTab:       {keyTab, '\t', 0},
	KeyBackspace: {keyLiteral, 0x7f, 0},
	KeyEscape:    {keyLiteral, 0x1b, 0},
	KeyUp:        {keyCSICursor, 'A', 0},
	KeyDown:      {keyCSICursor, 'B', 0},
	KeyRight:     {keyCSICursor, 'C', 0},
	KeyLeft:      {keyCSICursor, 'D', 0},
	KeyInsert:    {keyCSINum, '~', 2},
	KeyDelete:    {keyCSINum, '~', 3},
	KeyHome:      {keyCSICursor, 'H', 0},
	KeyEnd:       {keyCSICursor, 'F', 0},
	KeyPageUp:    {keyCSINum, '~', 5},
	KeyPageDown:  {keyCSINum, '~', 6},
	KeyF1:        {keySS3, 'P', 0},
	KeyF2:        {keySS3, 'Q', 0},
	KeyF3:        {keySS3, 'R', 0},
	KeyF4:        {keySS3, 'S', 0},
	KeyF5:        {keyCSINum, '~', 15},
	KeyF6:        {keyCSINum, '~', 17},
	KeyF7:        {keyCSINum, '~', 18},
	KeyF8:        {keyCSINum, '~', 19},
	KeyF9:        {keyCSINum, '~', 20},
	KeyF10:       {keyCSINum, '~', 21},
	KeyF11:       {keyCSINum, '~', 23},
	KeyF12:       {keyCSINum, '~', 24},
}

// keyForm is whether a program asked for keys in their extended form, in
// either of the two ways there are: xterm's modifyOtherKeys (CSI > 4 ; 2 m),
// and kitty's keyboard protocol, whose flags a program pushes and pops
// (CSI > 1 u, CSI < u). The terminal does not say it knows kitty's protocol,
// since it sends no more of it than this form, but a program may ask without
// checking.
type keyForm struct {
	modifyOther bool
	kitty       []int32
}

func (k *keyForm) extended() bool {
	return k.modifyOther || (len(k.kitty) > 0 && k.kitty[len(k.kitty)-1] != 0)
}

// ExtendedKeys reports whether the program asked for keys in their extended
// form, CSI number;modifiers u, which tells Shift+Return from Return and
// Ctrl+I from Tab.
func (s *Screen) ExtendedKeys() bool { return s.keys.extended() }

// maxKittyFlags is how many pushed flags are kept; the oldest go first.
const maxKittyFlags = 16

// watchKeyForm follows what programs ask about the form of keys.
func (s *Screen) watchKeyForm(p *xterm.EscapeSequenceParser) {
	csi := func(prefix byte, intermediates string, final byte, f func(first, second int32)) {
		id := xterm.FunctionIdentifier{Prefix: prefix, Intermediates: intermediates, Final: final}
		p.RegisterCsiHandler(id, func(params *xterm.Params) bool {
			var second int32
			if params.Length > 1 {
				second = params.Params[1]
			}
			f(params.Params[0], second)
			return false
		})
	}
	csi('>', "", 'm', func(resource, value int32) {
		switch resource {
		case 0: // with no value, every such setting goes back to how it starts
			s.keys.modifyOther = s.keys.modifyOther && value != 0
		case 4:
			s.keys.modifyOther = value > 0
		}
	})
	csi('>', "", 'n', func(resource, _ int32) {
		if resource == 4 {
			s.keys.modifyOther = false
		}
	})
	csi('>', "", 'u', func(flags, _ int32) {
		k := append(s.keys.kitty, flags)
		s.keys.kitty = k[max(0, len(k)-maxKittyFlags):]
	})
	csi('<', "", 'u', func(count, _ int32) {
		k := s.keys.kitty
		s.keys.kitty = k[:max(0, len(k)-int(max(1, count)))]
	})
	csi('=', "", 'u', func(flags, how int32) {
		if len(s.keys.kitty) == 0 {
			s.keys.kitty = append(s.keys.kitty, 0)
		}
		now := &s.keys.kitty[len(s.keys.kitty)-1]
		switch how {
		case 2:
			*now |= flags
		case 3:
			*now &^= flags
		default:
			*now = flags
		}
	})
	// Both resets turn it off.
	csi(0, "!", 'p', func(_, _ int32) { s.keys = keyForm{} })
	p.RegisterEscHandler(xterm.FunctionIdentifier{Final: 'c'}, func() bool {
		s.keys = keyForm{}
		return false
	})
}

// PressKey sends the sequence for a key. Which sequence depends on the
// modifiers and on modes the program selected: the same Up arrow sends
// ESC [ A to a shell and ESC O A to an editor that asked for application
// cursor keys.
func (s *Screen) PressKey(k Key, m Modifiers) {
	if seq := s.keySequence(k, m); seq != "" {
		s.write([]byte(seq))
	}
}

func (s *Screen) keySequence(k Key, m Modifiers) string {
	code, ok := keyCodes[k]
	if !ok {
		return ""
	}
	mod := int(m)
	kind := code.kind
	if kind == keyCSICursor {
		kind = keyCSI
		if s.ApplicationCursorKeys() {
			kind = keySS3
		}
	}
	switch kind {
	case keyTab:
		switch {
		case m == Shift, m&Shift != 0 && !s.ExtendedKeys():
			return "\x1b[Z"
		case m&Shift != 0:
			return fmt.Sprintf("\x1b[1;%dZ", mod+1)
		}
		return s.literal(code.literal, m)
	case keyEnter, keyLiteral:
		return s.literal(code.literal, m)
	case keySS3:
		if m == 0 {
			return "\x1bO" + string(code.literal)
		}
		return fmt.Sprintf("\x1b[1;%d%c", mod+1, code.literal)
	case keyCSI:
		if m == 0 {
			return "\x1b[" + string(code.literal)
		}
		return fmt.Sprintf("\x1b[1;%d%c", mod+1, code.literal)
	case keyCSINum:
		if m == 0 {
			return fmt.Sprintf("\x1b[%d%c", code.number, code.literal)
		}
		return fmt.Sprintf("\x1b[%d;%d%c", code.number, mod+1, code.literal)
	}
	return ""
}

// literal is a key that is one byte. Where no program asked for the extended
// form, Shift and Ctrl change that byte in two cases only. Ctrl+Backspace is
// Ctrl+W's, which removes a word in a shell. Shift+Return is ESC and Return,
// as Alt+Return is, which Claude Code and others take as a new line in what is
// being typed; a shell does nothing with it.
func (s *Screen) literal(b byte, m Modifiers) string {
	if m&(Shift|Ctrl) != 0 {
		switch {
		case s.ExtendedKeys():
			return fmt.Sprintf("\x1b[%d;%du", b, int(m)+1)
		case b == 0x7f && m&Ctrl != 0:
			b = 'w' & 0x1f
		case b == '\r' && m&Ctrl == 0:
			m |= Alt
		}
	}
	if m&Alt != 0 {
		return "\x1b" + string(b)
	}
	return string(b)
}

// TypeChar sends a character typed with modifiers held: Ctrl+C is the
// interrupt byte and Alt+x is ESC x. The combinations with no byte of their
// own, among them Ctrl+I, whose byte is Tab's, use the CSI u form where a
// program asked for it, and otherwise send what xterm does: Tab for Ctrl+I,
// and the character alone for one, such as Ctrl+1, that has no control
// character at all.
func (s *Screen) TypeChar(r rune, m Modifiers) {
	s.write([]byte(charSequence(r, m, s.ExtendedKeys())))
}

func charSequence(r rune, m Modifiers, extended bool) string {
	// Shift matters for no character but space: it has already chosen the
	// character.
	if r != ' ' {
		m &^= Shift
	}
	if m == 0 {
		return string(r)
	}
	var needsCSIu bool
	switch r {
	case 'i', 'j', 'm', '[':
		// Ctrl with these would be Tab, newline, Return and Escape.
		needsCSIu = true
	case '\\', ']', '^', '_':
		needsCSIu = false
	case ' ':
		needsCSIu = m&Shift != 0
	default:
		needsCSIu = r < 'a' || r > 'z'
	}
	if extended && needsCSIu && m&^Alt != 0 {
		return fmt.Sprintf("\x1b[%d;%du", r, int(m)+1)
	}
	if m&Ctrl != 0 {
		r = controlCharacter(r)
	}
	if m&Alt != 0 {
		return "\x1b" + string(r)
	}
	return string(r)
}

// controlCharacter is what Ctrl makes of a character, as X11 and with it
// xterm have it: the letters and the signs beside them in ASCII give the 32
// control characters, the digits 2 to 8 and the slash give those that are
// awkward to type, and every other character stays itself.
func controlCharacter(r rune) rune {
	switch {
	case r == ' ', r >= '@' && r < 0x7f:
		return r & 0x1f
	case r == '2':
		return 0
	case r >= '3' && r <= '7':
		return r - '3' + 0x1b
	case r == '8':
		return 0x7f
	case r == '/':
		return 0x1f
	}
	return r
}

// SendText sends text as if it were typed, one character at a time with no
// modifiers.
func (s *Screen) SendText(text string) {
	if text != "" {
		s.write([]byte(text))
	}
}

// Paste sends text as a paste. Line breaks become carriage returns, as
// typing Return would send, and the text is marked as pasted where the
// program asked for that, which is how an editor tells pasted text from
// typing and stops indenting it.
func (s *Screen) Paste(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\r")
	text = strings.ReplaceAll(text, "\n", "\r")
	if !utf8.ValidString(text) {
		text = strings.ToValidUTF8(text, "�")
	}
	if s.BracketedPaste() {
		// The markers must not be forged from inside the text.
		text = strings.ReplaceAll(text, "\x1b[201~", "")
		s.write([]byte("\x1b[200~" + text + "\x1b[201~"))
		return
	}
	s.SendText(text)
}
