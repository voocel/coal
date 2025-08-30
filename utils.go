package coal

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Symbols defines various Unicode symbol constants
const (
	// Direction arrows
	ArrowUp    = "↑"
	ArrowDown  = "↓"
	ArrowLeft  = "←"
	ArrowRight = "→"

	// Status symbols
	CheckMark = "✓"
	CrossMark = "✗"
	Question  = "?"
	Info      = "ⓘ"
	Warning   = "⚠"
	Error     = "✗"

	// Progress symbols
	ProgressEmpty = "░"
	ProgressFull  = "█"
	ProgressLight = "▒"
	ProgressMed   = "▓"

	// Border symbols
	BoxVertical       = "│"
	BoxHorizontal     = "─"
	BoxTopLeft        = "┌"
	BoxTopRight       = "┐"
	BoxBottomLeft     = "└"
	BoxBottomRight    = "┘"
	BoxVerticalRight  = "├"
	BoxVerticalLeft   = "┤"
	BoxHorizontalDown = "┬"
	BoxHorizontalUp   = "┴"
	BoxCross          = "┼"

	// Rounded border
	BoxRoundTopLeft     = "╭"
	BoxRoundTopRight    = "╮"
	BoxRoundBottomLeft  = "╰"
	BoxRoundBottomRight = "╯"

	// Selection symbols
	RadioSelected         = "●"
	RadioUnselected       = "○"
	CheckboxSelected      = "☑"
	CheckboxUnselected    = "☐"
	CheckboxIndeterminate = "☒"

	// Loading symbols
	SpinnerDot    = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"
	SpinnerLine   = "|/-\\"
	SpinnerCircle = "◐◓◑◒"
	SpinnerSquare = "▖▘▝▗"
)

// StringUtils provides string utility functions
type StringUtils struct{}

// Repeat repeats a string
func (StringUtils) Repeat(s string, count int) string {
	if count <= 0 {
		return ""
	}
	return strings.Repeat(s, count)
}

// PadLeft pads string on the left
func (StringUtils) PadLeft(s string, width int, padChar rune) string {
	currentWidth := DisplayWidth(s)
	if currentWidth >= width {
		return s
	}

	padding := width - currentWidth
	return strings.Repeat(string(padChar), padding) + s
}

// PadRight pads string on the right
func (StringUtils) PadRight(s string, width int, padChar rune) string {
	currentWidth := DisplayWidth(s)
	if currentWidth >= width {
		return s
	}

	padding := width - currentWidth
	return s + strings.Repeat(string(padChar), padding)
}

// PadCenter centers string with padding
func (StringUtils) PadCenter(s string, width int, padChar rune) string {
	currentWidth := DisplayWidth(s)
	if currentWidth >= width {
		return s
	}

	totalPadding := width - currentWidth
	leftPadding := totalPadding / 2
	rightPadding := totalPadding - leftPadding

	return strings.Repeat(string(padChar), leftPadding) + s + strings.Repeat(string(padChar), rightPadding)
}

// Truncate truncates string to specified width
func (StringUtils) Truncate(s string, maxWidth int, suffix string) string {
	if DisplayWidth(s) <= maxWidth {
		return s
	}

	if maxWidth <= DisplayWidth(suffix) {
		return suffix[:maxWidth]
	}

	targetWidth := maxWidth - DisplayWidth(suffix)
	truncated := TruncateString(s, targetWidth)
	return truncated + suffix
}

// RemoveAnsiCodes removes ANSI escape sequences
func (StringUtils) RemoveAnsiCodes(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

// SplitLines splits multi-line text
func (StringUtils) SplitLines(s string) []string {
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}

// JoinLines joins multi-line text
func (StringUtils) JoinLines(lines []string) string {
	return strings.Join(lines, "\n")
}

// IsEmpty checks if string is empty (including whitespace-only)
func (StringUtils) IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// CountLines counts the number of lines in string
func (StringUtils) CountLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// BoxUtils provides border utility functions
type BoxUtils struct{}

// DrawBox draws a border around content
func (BoxUtils) DrawBox(content string, width int, rounded bool) string {
	if width < 3 {
		return content
	}

	var (
		topLeft, topRight, bottomLeft, bottomRight string
		horizontal, vertical                       string
	)

	if rounded {
		topLeft, topRight = BoxRoundTopLeft, BoxRoundTopRight
		bottomLeft, bottomRight = BoxRoundBottomLeft, BoxRoundBottomRight
	} else {
		topLeft, topRight = BoxTopLeft, BoxTopRight
		bottomLeft, bottomRight = BoxBottomLeft, BoxBottomRight
	}

	horizontal, vertical = BoxHorizontal, BoxVertical

	lines := strings.Split(content, "\n")
	contentWidth := width - 2 // Subtract left and right border width

	var result strings.Builder

	// Top border
	result.WriteString(topLeft)
	result.WriteString(strings.Repeat(horizontal, width-2))
	result.WriteString(topRight)
	result.WriteString("\n")

	// Content lines
	for _, line := range lines {
		result.WriteString(vertical)
		if DisplayWidth(line) > contentWidth {
			line = TruncateString(line, contentWidth)
		}
		line = PadString(line, contentWidth, ' ')
		result.WriteString(line)
		result.WriteString(vertical)
		result.WriteString("\n")
	}

	// Bottom border
	result.WriteString(bottomLeft)
	result.WriteString(strings.Repeat(horizontal, width-2))
	result.WriteString(bottomRight)

	return result.String()
}

// DrawHorizontalLine draws a horizontal line
func (BoxUtils) DrawHorizontalLine(width int, char string) string {
	if width <= 0 {
		return ""
	}
	if char == "" {
		char = BoxHorizontal
	}
	return strings.Repeat(char, width)
}

// DrawVerticalLine draws a vertical line
func (BoxUtils) DrawVerticalLine(height int, char string) string {
	if height <= 0 {
		return ""
	}
	if char == "" {
		char = BoxVertical
	}

	var result strings.Builder
	for i := 0; i < height; i++ {
		if i > 0 {
			result.WriteString("\n")
		}
		result.WriteString(char)
	}
	return result.String()
}

// ProgressUtils provides progress-related utility functions
type ProgressUtils struct{}

// DrawProgressBar draws a progress bar
func (ProgressUtils) DrawProgressBar(current, max, width int, style string) string {
	if width <= 0 || max <= 0 {
		return ""
	}

	percentage := float64(current) / float64(max)
	if percentage > 1.0 {
		percentage = 1.0
	} else if percentage < 0.0 {
		percentage = 0.0
	}

	filled := int(float64(width) * percentage)
	empty := width - filled

	var fillChar, emptyChar string
	switch style {
	case "block":
		fillChar, emptyChar = ProgressFull, ProgressEmpty
	case "line":
		fillChar, emptyChar = "━", "─"
	case "dot":
		fillChar, emptyChar = "●", "○"
	default:
		fillChar, emptyChar = ProgressFull, ProgressEmpty
	}

	return strings.Repeat(fillChar, filled) + strings.Repeat(emptyChar, empty)
}

// GetSpinnerFrame gets a loading animation frame
func (ProgressUtils) GetSpinnerFrame(frameIndex int, style string) string {
	var frames string
	switch style {
	case "dot":
		frames = SpinnerDot
	case "line":
		frames = SpinnerLine
	case "circle":
		frames = SpinnerCircle
	case "square":
		frames = SpinnerSquare
	default:
		frames = SpinnerDot
	}

	runes := []rune(frames)
	if len(runes) == 0 {
		return ""
	}

	index := frameIndex % len(runes)
	return string(runes[index])
}

// ColorUtils provides color utility functions
type ColorUtils struct{}

// Gradient creates gradient colored text (simple implementation)
func (ColorUtils) Gradient(text string, startColor, endColor Color) string {
	// Simplified implementation: only use start color
	return NewStyle().Foreground(startColor).Apply(text)
}

// Rainbow creates rainbow colored text
func (ColorUtils) Rainbow(text string) string {
	colors := []Color{ColorRed, ColorYellow, ColorGreen, ColorCyan, ColorBlue, ColorMagenta}
	runes := []rune(text)

	var result strings.Builder
	for i, r := range runes {
		color := colors[i%len(colors)]
		styled := NewStyle().Foreground(color).Apply(string(r))
		result.WriteString(styled)
	}

	return result.String()
}

// InputUtils provides input-related utility functions
type InputUtils struct{}

// IsControlChar checks if character is a control character
func (InputUtils) IsControlChar(r rune) bool {
	return r < 32 || r == 127
}

// IsPrintable checks if character is printable
func (InputUtils) IsPrintable(r rune) bool {
	return unicode.IsPrint(r)
}

// IsAlphaNumeric checks if character is alphanumeric
func (InputUtils) IsAlphaNumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// SanitizeInput cleans input text
func (InputUtils) SanitizeInput(s string) string {
	var result strings.Builder
	for _, r := range s {
		if unicode.IsPrint(r) || r == '\t' {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// ValidateEmail performs simple email validation
func (InputUtils) ValidateEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// TextUtils provides text processing utility functions
type TextUtils struct{}

// WordWrap performs intelligent text wrapping
func (TextUtils) WordWrap(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	paragraphs := strings.Split(text, "\n")
	var result []string

	for _, paragraph := range paragraphs {
		if paragraph == "" {
			result = append(result, "")
			continue
		}

		wrapped := WrapText(paragraph, width)
		result = append(result, wrapped...)
	}

	return result
}

// AlignText aligns text
func (TextUtils) AlignText(text string, width int, alignment string) string {
	switch alignment {
	case "left":
		return PadString(text, width, ' ')
	case "right":
		return StringUtils{}.PadLeft(text, width, ' ')
	case "center":
		return CenterString(text, width)
	default:
		return text
	}
}

// IndentText indents text
func (TextUtils) IndentText(text string, indent int) string {
	if indent <= 0 {
		return text
	}

	indentStr := strings.Repeat(" ", indent)
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		if line != "" {
			lines[i] = indentStr + line
		}
	}

	return strings.Join(lines, "\n")
}

// Global utility instances
var (
	String    = StringUtils{}
	Box       = BoxUtils{}
	ProgressU = ProgressUtils{}
	ColorU    = ColorUtils{}
	InputU    = InputUtils{}
	Text      = TextUtils{}
)

// Helper functions

// Min returns the minimum value
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum value
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp constrains value to specified range
func Clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// IsKeyPressed checks if specific key is pressed
func IsKeyPressed(key Key, target string) bool {
	return strings.ToLower(key.Name) == strings.ToLower(target)
}

// IsEnterPressed checks if Enter key is pressed
func IsEnterPressed(key Key) bool {
	return IsKeyPressed(key, "enter") || IsKeyPressed(key, "return")
}

// IsEscapePressed checks if ESC key is pressed
func IsEscapePressed(key Key) bool {
	return IsKeyPressed(key, "escape") || IsKeyPressed(key, "esc")
}

// IsCtrlC checks if Ctrl+C is pressed
func IsCtrlC(key Key) bool {
	return key.Ctrl && (IsKeyPressed(key, "c") || key.Rune == 3)
}

// FormatFileSize formats file size
func FormatFileSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

// FormatDuration formats time duration
func FormatDuration(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	} else if seconds < 3600 {
		return fmt.Sprintf("%dm%ds", seconds/60, seconds%60)
	} else {
		hours := seconds / 3600
		minutes := (seconds % 3600) / 60
		return fmt.Sprintf("%dh%dm", hours, minutes)
	}
}

// ParseKeySequence parses key sequence string
func ParseKeySequence(sequence string) []Key {
	var keys []Key

	parts := strings.Split(sequence, " ")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		key := Key{Name: strings.ToLower(part)}
		if len(part) == 1 && utf8.ValidString(part) {
			key.Rune = []rune(part)[0]
		}

		keys = append(keys, key)
	}

	return keys
}

// ContextWithTimeout creates context with timeout
func ContextWithTimeout(parent context.Context, seconds int) (context.Context, context.CancelFunc) {
	duration := time.Duration(seconds) * time.Second
	return context.WithTimeout(parent, duration)
}
