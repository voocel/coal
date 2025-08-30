package coal

import "fmt"

// Color represents a color type
type Color int

// Basic color constants
const (
	ColorDefault Color = iota
	ColorBlack
	ColorRed
	ColorGreen
	ColorYellow
	ColorBlue
	ColorMagenta
	ColorCyan
	ColorWhite
	ColorBrightBlack
	ColorBrightRed
	ColorBrightGreen
	ColorBrightYellow
	ColorBrightBlue
	ColorBrightMagenta
	ColorBrightCyan
	ColorBrightWhite
)

// ANSI color code mapping
var colorCodes = map[Color]int{
	ColorDefault:       -1,
	ColorBlack:         30,
	ColorRed:           31,
	ColorGreen:         32,
	ColorYellow:        33,
	ColorBlue:          34,
	ColorMagenta:       35,
	ColorCyan:          36,
	ColorWhite:         37,
	ColorBrightBlack:   90,
	ColorBrightRed:     91,
	ColorBrightGreen:   92,
	ColorBrightYellow:  93,
	ColorBrightBlue:    94,
	ColorBrightMagenta: 95,
	ColorBrightCyan:    96,
	ColorBrightWhite:   97,
}

// Style defines text styling options
type Style struct {
	FgColor       Color // Foreground color
	BgColor       Color // Background color
	Bold          bool  // Bold text
	Italic        bool  // Italic text
	Underline     bool  // Underlined text
	Strikethrough bool  // Strikethrough text
	Dim           bool  // Dimmed text
	Blink         bool  // Blinking text
	Reverse       bool  // Reverse foreground and background colors
}

// NewStyle creates a new style
func NewStyle() Style {
	return Style{
		FgColor: ColorDefault,
		BgColor: ColorDefault,
	}
}

// Foreground sets foreground color
func (s Style) Foreground(color Color) Style {
	s.FgColor = color
	return s
}

// Background sets background color
func (s Style) Background(color Color) Style {
	s.BgColor = color
	return s
}

// SetBold sets bold text
func (s Style) SetBold(bold bool) Style {
	s.Bold = bold
	return s
}

// SetItalic sets italic text
func (s Style) SetItalic(italic bool) Style {
	s.Italic = italic
	return s
}

// SetUnderline sets underlined text
func (s Style) SetUnderline(underline bool) Style {
	s.Underline = underline
	return s
}

// SetStrikethrough sets strikethrough text
func (s Style) SetStrikethrough(strikethrough bool) Style {
	s.Strikethrough = strikethrough
	return s
}

// SetDim sets dimmed text
func (s Style) SetDim(dim bool) Style {
	s.Dim = dim
	return s
}

// SetBlink sets blinking text
func (s Style) SetBlink(blink bool) Style {
	s.Blink = blink
	return s
}

// SetReverse sets reverse video
func (s Style) SetReverse(reverse bool) Style {
	s.Reverse = reverse
	return s
}

// Apply applies the style to text
func (s Style) Apply(text string) string {
	if text == "" {
		return text
	}

	var codes []int

	// Add foreground color
	if s.FgColor != ColorDefault {
		if code, ok := colorCodes[s.FgColor]; ok {
			codes = append(codes, code)
		}
	}

	// Add background color
	if s.BgColor != ColorDefault {
		if code, ok := colorCodes[s.BgColor]; ok {
			codes = append(codes, code+10) // Background color code = foreground color code + 10
		}
	}

	// Add text styles
	if s.Bold {
		codes = append(codes, 1)
	}
	if s.Dim {
		codes = append(codes, 2)
	}
	if s.Italic {
		codes = append(codes, 3)
	}
	if s.Underline {
		codes = append(codes, 4)
	}
	if s.Blink {
		codes = append(codes, 5)
	}
	if s.Reverse {
		codes = append(codes, 7)
	}
	if s.Strikethrough {
		codes = append(codes, 9)
	}

	if len(codes) == 0 {
		return text
	}

	// Build ANSI escape sequence
	var codeStr string
	for i, code := range codes {
		if i > 0 {
			codeStr += ";"
		}
		codeStr += fmt.Sprintf("%d", code)
	}

	return fmt.Sprintf("\033[%sm%s\033[0m", codeStr, text)
}

// String returns string representation of the style
func (s Style) String() string {
	return fmt.Sprintf("Style{FgColor:%d, BgColor:%d, Bold:%t, Italic:%t, Underline:%t, Strikethrough:%t, Dim:%t, Blink:%t, Reverse:%t}",
		s.FgColor, s.BgColor, s.Bold, s.Italic, s.Underline, s.Strikethrough, s.Dim, s.Blink, s.Reverse)
}

// Predefined styles
var (
	// Basic styles
	StyleDefault = NewStyle()
	StyleBold    = NewStyle().SetBold(true)
	StyleDim     = NewStyle().SetDim(true)
	StyleItalic  = NewStyle().SetItalic(true)

	// Color styles
	StyleRed     = NewStyle().Foreground(ColorRed)
	StyleGreen   = NewStyle().Foreground(ColorGreen)
	StyleYellow  = NewStyle().Foreground(ColorYellow)
	StyleBlue    = NewStyle().Foreground(ColorBlue)
	StyleMagenta = NewStyle().Foreground(ColorMagenta)
	StyleCyan    = NewStyle().Foreground(ColorCyan)
	StyleWhite   = NewStyle().Foreground(ColorWhite)

	// Bright color styles
	StyleBrightRed     = NewStyle().Foreground(ColorBrightRed)
	StyleBrightGreen   = NewStyle().Foreground(ColorBrightGreen)
	StyleBrightYellow  = NewStyle().Foreground(ColorBrightYellow)
	StyleBrightBlue    = NewStyle().Foreground(ColorBrightBlue)
	StyleBrightMagenta = NewStyle().Foreground(ColorBrightMagenta)
	StyleBrightCyan    = NewStyle().Foreground(ColorBrightCyan)
	StyleBrightWhite   = NewStyle().Foreground(ColorBrightWhite)
)

func Red(text string) string     { return StyleRed.Apply(text) }
func Green(text string) string   { return StyleGreen.Apply(text) }
func Yellow(text string) string  { return StyleYellow.Apply(text) }
func Blue(text string) string    { return StyleBlue.Apply(text) }
func Magenta(text string) string { return StyleMagenta.Apply(text) }
func Cyan(text string) string    { return StyleCyan.Apply(text) }
func White(text string) string   { return StyleWhite.Apply(text) }

func Bold(text string) string   { return StyleBold.Apply(text) }
func Dim(text string) string    { return StyleDim.Apply(text) }
func Italic(text string) string { return StyleItalic.Apply(text) }
