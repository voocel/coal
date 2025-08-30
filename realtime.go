package coal

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// RealTimeStream real-time streaming component - suitable for real AI application scenarios
type RealTimeStream struct {
	mu    sync.RWMutex
	theme Theme
	state State

	content strings.Builder // Accumulated complete content

	prefix      string
	prefixShown bool // Whether prefix has been shown
	style       Style
	prefixStyle Style
	maxWidth    int

	onChunk    func(chunk string)   // Callback for each chunk
	onComplete func(content string) // Callback when complete
	onStart    func()               // Callback when starting
}

// NewRealTimeStream creates real-time streaming component
func NewRealTimeStream() *RealTimeStream {
	return &RealTimeStream{
		theme:       ThemeDefault,
		maxWidth:    80,
		style:       NewStyle(),
		prefixStyle: NewStyle(),
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

// SetPrefix sets prefix
func (rts *RealTimeStream) SetPrefix(prefix string) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.prefix = prefix
	return rts
}

// SetStyle sets text style
func (rts *RealTimeStream) SetStyle(style Style) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.style = style
	return rts
}

// SetPrefixStyle sets prefix style
func (rts *RealTimeStream) SetPrefixStyle(style Style) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.prefixStyle = style
	return rts
}

// SetMaxWidth sets maximum width
func (rts *RealTimeStream) SetMaxWidth(width int) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.maxWidth = width
	return rts
}

// OnChunk sets chunk callback
func (rts *RealTimeStream) OnChunk(callback func(chunk string)) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.onChunk = callback
	return rts
}

// OnComplete sets completion callback
func (rts *RealTimeStream) OnComplete(callback func(content string)) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.onComplete = callback
	return rts
}

// OnStart sets start callback
func (rts *RealTimeStream) OnStart(callback func()) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.onStart = callback
	return rts
}

// Start begins streaming display (shows prefix)
func (rts *RealTimeStream) Start() {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	if !rts.prefixShown && rts.prefix != "" {
		styledPrefix := rts.prefixStyle.Apply(rts.prefix)
		fmt.Print(styledPrefix)
		rts.prefixShown = true
	}

	if rts.onStart != nil {
		go rts.onStart()
	}
}

// Append appends and immediately displays new text chunk
func (rts *RealTimeStream) Append(chunk string) *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	// Ensure prefix is shown
	if !rts.prefixShown && rts.prefix != "" {
		styledPrefix := rts.prefixStyle.Apply(rts.prefix)
		fmt.Print(styledPrefix)
		rts.prefixShown = true
	}

	// Accumulate content
	rts.content.WriteString(chunk)

	// Immediately display new chunk
	styledChunk := rts.style.Apply(chunk)
	fmt.Print(styledChunk)

	// Execute chunk callback
	if rts.onChunk != nil {
		go rts.onChunk(chunk)
	}

	return rts
}

// Complete marks streaming display as finished
func (rts *RealTimeStream) Complete() {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.state.Type = StateSubmit

	if rts.onComplete != nil {
		content := rts.content.String()
		go rts.onComplete(content)
	}
}

// GetContent gets current accumulated complete content
func (rts *RealTimeStream) GetContent() string {
	rts.mu.RLock()
	defer rts.mu.RUnlock()

	return rts.content.String()
}

// Clear clears content
func (rts *RealTimeStream) Clear() *RealTimeStream {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.content.Reset()
	rts.prefixShown = false
	rts.state.Type = StateInitial
	return rts
}

// Render renders component (returns complete content)
func (rts *RealTimeStream) Render(ctx context.Context) string {
	rts.mu.RLock()
	defer rts.mu.RUnlock()

	if !rts.state.Visible {
		return ""
	}

	content := rts.prefix + rts.content.String()
	return rts.style.Apply(content)
}

// HandleEvent handles events
func (rts *RealTimeStream) HandleEvent(event Event) error {
	// Real-time streaming components typically don't need to handle events
	return nil
}

// SetTheme sets theme
func (rts *RealTimeStream) SetTheme(theme Theme) {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.theme = theme
	if rts.style.FgColor == ColorDefault {
		rts.style = theme.Foreground()
	}
	if rts.prefixStyle.FgColor == ColorDefault {
		rts.prefixStyle = theme.Secondary()
	}
}

// State gets state
func (rts *RealTimeStream) State() State {
	rts.mu.RLock()
	defer rts.mu.RUnlock()

	rts.state.Value = rts.content.String()
	return rts.state
}

// SetState sets state
func (rts *RealTimeStream) SetState(state State) {
	rts.mu.Lock()
	defer rts.mu.Unlock()

	rts.state = state
}

// Convenience constructors

// NewAIRealTimeStream creates AI-specific real-time streaming component
func NewAIRealTimeStream() *RealTimeStream {
	return NewRealTimeStream().
		SetPrefix("AI: ").
		SetPrefixStyle(NewStyle().Foreground(ColorGreen).SetBold(true))
}

// NewUserRealTimeStream creates user-specific real-time streaming component (though users typically don't need streaming)
func NewUserRealTimeStream() *RealTimeStream {
	return NewRealTimeStream().
		SetPrefix("You: ").
		SetPrefixStyle(NewStyle().Foreground(ColorBlue).SetBold(true))
}

// NewSystemRealTimeStream creates system-specific real-time streaming component
func NewSystemRealTimeStream() *RealTimeStream {
	return NewRealTimeStream().
		SetPrefix("System: ").
		SetPrefixStyle(NewStyle().Foreground(ColorYellow).SetBold(true))
}
