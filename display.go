package coal

import (
	"context"
	"strings"
	"sync"
)

// TextDisplay general text display component
type TextDisplay struct {
	mu    sync.RWMutex
	theme Theme
	state State

	// Content configuration
	text   string
	prefix string // Prefix, e.g. "User: ", "AI: "
	suffix string // Suffix

	// Style configuration
	style       Style // Text style
	prefixStyle Style // Prefix style
	suffixStyle Style // Suffix style

	// Layout configuration
	border   bool // Whether to show border
	rounded  bool // Whether to use rounded border
	padding  int  // Padding
	maxWidth int  // Maximum width
	minWidth int  // Minimum width

	// Alignment
	align string // left, center, right

	// Behavior configuration
	wordWrap bool // Whether to auto wrap
	markdown bool // Whether to enable Markdown rendering
}

// NewTextDisplay creates a new text display component
func NewTextDisplay() *TextDisplay {
	return &TextDisplay{
		theme:       ThemeDefault,
		maxWidth:    80,
		minWidth:    10,
		align:       "left",
		wordWrap:    true,
		style:       NewStyle(),
		prefixStyle: NewStyle(),
		suffixStyle: NewStyle(),
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetText sets display text
func (td *TextDisplay) SetText(text string) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.text = text
	td.markDirty()
	return td
}

// SetPrefix sets prefix
func (td *TextDisplay) SetPrefix(prefix string) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.prefix = prefix
	td.markDirty()
	return td
}

// SetSuffix sets suffix
func (td *TextDisplay) SetSuffix(suffix string) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.suffix = suffix
	td.markDirty()
	return td
}

// SetStyle sets text style
func (td *TextDisplay) SetStyle(style Style) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.style = style
	td.markDirty()
	return td
}

// SetPrefixStyle sets prefix style
func (td *TextDisplay) SetPrefixStyle(style Style) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.prefixStyle = style
	td.markDirty()
	return td
}

// SetBorder sets border
func (td *TextDisplay) SetBorder(border, rounded bool) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.border = border
	td.rounded = rounded
	td.markDirty()
	return td
}

// SetPadding sets padding
func (td *TextDisplay) SetPadding(padding int) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.padding = padding
	td.markDirty()
	return td
}

// SetWidth sets width
func (td *TextDisplay) SetWidth(maxWidth, minWidth int) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	if maxWidth > 0 {
		td.maxWidth = maxWidth
	}
	if minWidth > 0 {
		td.minWidth = minWidth
	}
	td.markDirty()
	return td
}

// SetMaxWidth sets maximum width (simplified version for method chaining)
func (td *TextDisplay) SetMaxWidth(maxWidth int) *TextDisplay {
	return td.SetWidth(maxWidth, td.minWidth)
}

// SetAlign sets alignment
func (td *TextDisplay) SetAlign(align string) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.align = align
	td.markDirty()
	return td
}

// SetWordWrap sets automatic word wrapping
func (td *TextDisplay) SetWordWrap(wordWrap bool) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.wordWrap = wordWrap
	td.markDirty()
	return td
}

// SetMarkdown sets Markdown rendering
func (td *TextDisplay) SetMarkdown(markdown bool) *TextDisplay {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.markdown = markdown
	td.markDirty()
	return td
}

// Render renders component
func (td *TextDisplay) Render(ctx context.Context) string {
	td.mu.RLock()
	defer td.mu.RUnlock()

	if !td.state.Visible {
		return ""
	}

	// Process content
	content := td.processContent()

	// Add border (if needed)
	if td.border {
		content = td.addBorder(content)
	}

	return content
}

// processContent processes content (wrapping, alignment, etc.)
func (td *TextDisplay) processContent() string {
	var result strings.Builder

	// Process text content
	text := td.text
	// TODO: Add Markdown rendering support
	// if td.markdown {
	//     text = Text.RenderBasicMarkdown(text)
	// }

	// Calculate available width
	availableWidth := td.maxWidth
	if td.border {
		availableWidth -= 4 // Border + margins
	}
	if td.padding > 0 {
		availableWidth -= td.padding * 2
	}

	// Handle line wrapping
	var lines []string
	if td.wordWrap && availableWidth > 0 {
		lines = WrapText(text, availableWidth)
	} else {
		lines = strings.Split(text, "\n")
	}

	// Process each line
	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}

		// Add padding
		if td.padding > 0 {
			result.WriteString(strings.Repeat(" ", td.padding))
		}

		// Add prefix (first line only)
		if i == 0 && td.prefix != "" {
			styledPrefix := td.prefixStyle.Apply(td.prefix)
			result.WriteString(styledPrefix)
		}

		// Handle alignment
		processedLine := td.alignLine(line, availableWidth)
		styledLine := td.style.Apply(processedLine)
		result.WriteString(styledLine)

		// Add suffix (last line only)
		if i == len(lines)-1 && td.suffix != "" {
			styledSuffix := td.suffixStyle.Apply(td.suffix)
			result.WriteString(styledSuffix)
		}

		// Add padding
		if td.padding > 0 {
			result.WriteString(strings.Repeat(" ", td.padding))
		}
	}

	return result.String()
}

// alignLine aligns single line text
func (td *TextDisplay) alignLine(line string, width int) string {
	if width <= 0 {
		return line
	}

	switch td.align {
	case "center":
		return CenterString(line, width)
	case "right":
		return String.PadLeft(line, width, ' ')
	default: // left
		return PadString(line, width, ' ')
	}
}

// addBorder adds border
func (td *TextDisplay) addBorder(content string) string {
	return Box.DrawBox(content, td.maxWidth, td.rounded)
}

// HandleEvent handles events (text display components typically don't handle events)
func (td *TextDisplay) HandleEvent(event Event) error {
	return nil
}

// SetTheme sets theme
func (td *TextDisplay) SetTheme(theme Theme) {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.theme = theme

	// Apply theme to default styles
	if td.style.FgColor == ColorDefault && td.style.BgColor == ColorDefault {
		td.style = theme.Foreground()
	}
	if td.prefixStyle.FgColor == ColorDefault && td.prefixStyle.BgColor == ColorDefault {
		td.prefixStyle = theme.Secondary()
	}

	td.markDirty()
}

// State gets state
func (td *TextDisplay) State() State {
	td.mu.RLock()
	defer td.mu.RUnlock()

	return td.state
}

// SetState sets state
func (td *TextDisplay) SetState(state State) {
	td.mu.Lock()
	defer td.mu.Unlock()

	td.state = state
	if val, ok := state.Value.(string); ok {
		td.text = val
	}
}

// GetText gets text content
func (td *TextDisplay) GetText() string {
	td.mu.RLock()
	defer td.mu.RUnlock()

	return td.text
}

// markDirty marks as needing re-render
func (td *TextDisplay) markDirty() {
	td.state.Dirty = true
}

// Convenience constructors

// NewUserMessage creates user message style TextDisplay
func NewUserMessage(text string) *TextDisplay {
	return NewTextDisplay().
		SetText(text).
		SetPrefix("You: ").
		SetPrefixStyle(NewStyle().Foreground(ColorBlue).SetBold(true))
}

// NewAIMessage creates AI message style TextDisplay
func NewAIMessage(text string) *TextDisplay {
	return NewTextDisplay().
		SetText(text).
		SetPrefix("AI: ").
		SetPrefixStyle(NewStyle().Foreground(ColorGreen).SetBold(true)).
		SetMarkdown(true)
}

// NewSystemMessage creates system message style TextDisplay
func NewSystemMessage(text string) *TextDisplay {
	return NewTextDisplay().
		SetText(text).
		SetPrefix("System: ").
		SetPrefixStyle(NewStyle().Foreground(ColorYellow).SetBold(true))
}

// NewCodeBlock creates code block style TextDisplay
func NewCodeBlock(code string) *TextDisplay {
	return NewTextDisplay().
		SetText("```\n"+code+"\n```").
		SetBorder(true, false).
		SetMarkdown(true).
		SetStyle(NewStyle().Foreground(ColorCyan))
}
