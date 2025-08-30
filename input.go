package coal

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// TextInput represents a text input component
type TextInput struct {
	mu          sync.RWMutex
	theme       Theme
	state       State
	message     string
	placeholder string
	value       string
	maxLength   int
	validator   ValidatorFunc[string]
	maskChar    rune
	width       int
	height      int
	multiline   bool
	eventBus    *EventBus
	onSubmit    func(string)
	onCancel    func()
	onChange    func(string)
}

// NewTextInput creates a new text input component
func NewTextInput() *TextInput {
	return &TextInput{
		theme:    ThemeDefault,
		width:    40,
		height:   1,
		eventBus: NewEventBus(100),
		state: State{
			Type:    StateInitial,
			Visible: true,
			Cursor:  0,
		},
	}
}

// SetMessage sets the prompt message
func (t *TextInput) SetMessage(message string) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.message = message
	t.markDirty()
	return t
}

// SetPlaceholder sets the placeholder text
func (t *TextInput) SetPlaceholder(placeholder string) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.placeholder = placeholder
	t.markDirty()
	return t
}

// SetValue sets the input value
func (t *TextInput) SetValue(value string) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.maxLength > 0 && len(value) > t.maxLength {
		value = value[:t.maxLength]
	}

	t.value = value
	t.state.Value = value
	t.state.Cursor = len([]rune(value))
	t.markDirty()

	if t.onChange != nil {
		go t.onChange(value)
	}

	return t
}

// SetMaxLength sets the maximum input length
func (t *TextInput) SetMaxLength(maxLength int) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.maxLength = maxLength
	return t
}

// SetValidator sets the input validator
func (t *TextInput) SetValidator(validator ValidatorFunc[string]) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.validator = validator
	return t
}

// SetWidth sets the input width
func (t *TextInput) SetWidth(width int) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.width = width
	t.markDirty()
	return t
}

// SetMultiline sets multiline mode
func (t *TextInput) SetMultiline(multiline bool, height int) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.multiline = multiline
	if multiline && height > 1 {
		t.height = height
	}
	t.markDirty()
	return t
}

// OnSubmit sets the submit callback
func (t *TextInput) OnSubmit(callback func(string)) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.onSubmit = callback
	return t
}

// OnCancel sets the cancel callback
func (t *TextInput) OnCancel(callback func()) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.onCancel = callback
	return t
}

// OnChange sets the value change callback
func (t *TextInput) OnChange(callback func(string)) *TextInput {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.onChange = callback
	return t
}

// Render renders the input component
func (t *TextInput) Render(ctx context.Context) string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.state.Visible {
		return ""
	}

	var result strings.Builder

	// Render message
	if t.message != "" {
		messageStyle := t.theme.Foreground()
		if t.state.Focused {
			messageStyle = t.theme.Focused()
		}
		result.WriteString(messageStyle.Apply(t.message))
		result.WriteString("\n")
	}

	// Render input box
	inputContent := t.renderInput()
	result.WriteString(inputContent)

	// Render error message
	if t.state.Error != nil {
		result.WriteString("\n")
		errorStyle := t.theme.Error()
		result.WriteString(errorStyle.Apply("✗ " + t.state.Error.Error()))
	}

	return result.String()
}

// renderInput renders the input area
func (t *TextInput) renderInput() string {
	borderStyle := t.theme.Border()
	contentStyle := t.theme.Foreground()

	if t.state.Focused {
		borderStyle = t.theme.Focused()
	}

	if t.state.Type == StateError {
		borderStyle = t.theme.Error()
	}

	displayValue := t.value
	if t.maskChar != 0 {
		// Password input mode
		displayValue = strings.Repeat(string(t.maskChar), len([]rune(t.value)))
	}

	// Handle placeholder
	if displayValue == "" && t.placeholder != "" {
		displayValue = t.placeholder
		contentStyle = t.theme.Secondary()
	}

	if t.multiline {
		return t.renderMultilineInput(displayValue, borderStyle, contentStyle)
	}

	return t.renderSingleLineInput(displayValue, borderStyle, contentStyle)
}

// renderSingleLineInput renders single line input
func (t *TextInput) renderSingleLineInput(displayValue string, borderStyle, contentStyle Style) string {
	contentWidth := t.width - 4 // Subtract border and padding

	// Handle cursor position
	runes := []rune(displayValue)
	cursor := t.state.Cursor

	var displayText string
	if t.state.Focused && cursor >= 0 && cursor <= len(runes) {
		// Show cursor
		before := string(runes[:min(cursor, len(runes))])
		after := ""
		cursorChar := " "

		if cursor < len(runes) {
			cursorChar = string(runes[cursor])
			after = string(runes[cursor+1:])
		}

		// Apply cursor style (reverse display)
		cursorStyle := NewStyle().SetReverse(true)
		displayText = contentStyle.Apply(before) + cursorStyle.Apply(cursorChar) + contentStyle.Apply(after)
	} else {
		displayText = contentStyle.Apply(displayValue)
	}

	// Truncate or pad to appropriate width
	if DisplayWidth(String.RemoveAnsiCodes(displayText)) > contentWidth {
		displayText = TruncateString(displayText, contentWidth)
	} else {
		padLength := contentWidth - DisplayWidth(String.RemoveAnsiCodes(displayText))
		displayText += strings.Repeat(" ", padLength)
	}

	// Build borders
	topBorder := borderStyle.Apply("┌" + strings.Repeat("─", t.width-2) + "┐")
	contentLine := borderStyle.Apply("│") + " " + displayText + " " + borderStyle.Apply("│")
	bottomBorder := borderStyle.Apply("└" + strings.Repeat("─", t.width-2) + "┘")

	return topBorder + "\n" + contentLine + "\n" + bottomBorder
}

// renderMultilineInput renders multiline input
func (t *TextInput) renderMultilineInput(displayValue string, borderStyle, contentStyle Style) string {
	contentWidth := t.width - 4
	lines := strings.Split(displayValue, "\n")

	// Ensure sufficient number of lines
	for len(lines) < t.height {
		lines = append(lines, "")
	}

	var result strings.Builder

	// Top border
	result.WriteString(borderStyle.Apply("┌" + strings.Repeat("─", t.width-2) + "┐"))
	result.WriteString("\n")

	// Content lines
	for i := 0; i < t.height; i++ {
		result.WriteString(borderStyle.Apply("│"))
		result.WriteString(" ")

		if i < len(lines) {
			line := lines[i]
			if DisplayWidth(line) > contentWidth {
				line = TruncateString(line, contentWidth)
			} else {
				line = PadString(line, contentWidth, ' ')
			}
			result.WriteString(contentStyle.Apply(line))
		} else {
			result.WriteString(strings.Repeat(" ", contentWidth))
		}

		result.WriteString(" ")
		result.WriteString(borderStyle.Apply("│"))

		if i < t.height-1 {
			result.WriteString("\n")
		}
	}

	result.WriteString("\n")

	// Bottom border
	result.WriteString(borderStyle.Apply("└" + strings.Repeat("─", t.width-2) + "┘"))

	return result.String()
}

// HandleEvent handles events
func (t *TextInput) HandleEvent(event Event) error {
	if event.Type != EventTypeKey {
		return nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	key := event.Key

	// Handle special keys
	switch {
	case IsEnterPressed(key):
		return t.handleSubmit()
	case IsEscapePressed(key):
		return t.handleCancel()
	case IsCtrlC(key):
		return t.handleCancel()
	case key.Name == "backspace":
		return t.handleBackspace()
	case key.Name == "delete":
		return t.handleDelete()
	case key.Name == "left":
		return t.handleCursorLeft()
	case key.Name == "right":
		return t.handleCursorRight()
	case key.Name == "home":
		return t.handleHome()
	case key.Name == "end":
		return t.handleEnd()
	default:
		// Handle regular character input
		if key.Rune != 0 && InputU.IsPrintable(key.Rune) {
			return t.handleCharInput(key.Rune)
		}
	}

	return nil
}

// handleSubmit handles submission
func (t *TextInput) handleSubmit() error {
	// Validate input
	if t.validator != nil {
		if err := t.validator(t.value); err != nil {
			t.state.Type = StateError
			t.state.Error = err
			t.markDirty()
			return nil
		}
	}

	t.state.Type = StateSubmit
	t.state.Error = nil
	t.markDirty()

	if t.onSubmit != nil {
		go t.onSubmit(t.value)
	}

	return nil
}

// handleCancel handles cancellation
func (t *TextInput) handleCancel() error {
	t.state.Type = StateCancel
	t.markDirty()

	if t.onCancel != nil {
		go t.onCancel()
	}

	return nil
}

// handleBackspace handles backspace key
func (t *TextInput) handleBackspace() error {
	if t.state.Cursor > 0 {
		runes := []rune(t.value)
		newRunes := append(runes[:t.state.Cursor-1], runes[t.state.Cursor:]...)
		t.value = string(newRunes)
		t.state.Value = t.value
		t.state.Cursor--
		t.markDirty()

		if t.onChange != nil {
			go t.onChange(t.value)
		}
	}
	return nil
}

// handleDelete handles delete key
func (t *TextInput) handleDelete() error {
	runes := []rune(t.value)
	if t.state.Cursor < len(runes) {
		newRunes := append(runes[:t.state.Cursor], runes[t.state.Cursor+1:]...)
		t.value = string(newRunes)
		t.state.Value = t.value
		t.markDirty()

		if t.onChange != nil {
			go t.onChange(t.value)
		}
	}
	return nil
}

// handleCursorLeft handles left arrow
func (t *TextInput) handleCursorLeft() error {
	if t.state.Cursor > 0 {
		t.state.Cursor--
		t.markDirty()
	}
	return nil
}

// handleCursorRight handles right arrow
func (t *TextInput) handleCursorRight() error {
	runes := []rune(t.value)
	if t.state.Cursor < len(runes) {
		t.state.Cursor++
		t.markDirty()
	}
	return nil
}

// handleHome handles Home key
func (t *TextInput) handleHome() error {
	t.state.Cursor = 0
	t.markDirty()
	return nil
}

// handleEnd handles End key
func (t *TextInput) handleEnd() error {
	t.state.Cursor = len([]rune(t.value))
	t.markDirty()
	return nil
}

// handleCharInput handles character input
func (t *TextInput) handleCharInput(char rune) error {
	// Check maximum length limit
	if t.maxLength > 0 && len([]rune(t.value)) >= t.maxLength {
		return nil
	}

	runes := []rune(t.value)
	newRunes := append(runes[:t.state.Cursor], append([]rune{char}, runes[t.state.Cursor:]...)...)
	t.value = string(newRunes)
	t.state.Value = t.value
	t.state.Cursor++
	t.markDirty()

	if t.onChange != nil {
		go t.onChange(t.value)
	}

	return nil
}

// SetTheme sets the theme
func (t *TextInput) SetTheme(theme Theme) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.theme = theme
	t.markDirty()
}

// State returns the current state
func (t *TextInput) State() State {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.state
}

// SetState sets the state
func (t *TextInput) SetState(state State) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.state = state
	if val, ok := state.Value.(string); ok {
		t.value = val
	}
}

// Focus gives focus to the input
func (t *TextInput) Focus() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.state.Focused = true
	t.state.Type = StateActive
	t.markDirty()
}

// Blur removes focus from the input
func (t *TextInput) Blur() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.state.Focused = false
	if t.state.Type == StateActive {
		t.state.Type = StateInitial
	}
	t.markDirty()
}

// GetValue returns the input value
func (t *TextInput) GetValue() string {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return t.value
}

// markDirty marks the input as needing re-render
func (t *TextInput) markDirty() {
	t.state.Dirty = true
}

// min helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// PasswordInput represents a password input component
type PasswordInput struct {
	*TextInput
	showPassword bool
}

// NewPasswordInput creates a password input component
func NewPasswordInput() *PasswordInput {
	textInput := NewTextInput()
	textInput.maskChar = '*'

	return &PasswordInput{
		TextInput: textInput,
	}
}

// SetShowPassword sets whether to show password
func (p *PasswordInput) SetShowPassword(show bool) *PasswordInput {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.showPassword = show
	if show {
		p.maskChar = 0
	} else {
		p.maskChar = '*'
	}
	p.markDirty()
	return p
}

// TogglePasswordVisibility toggles password visibility
func (p *PasswordInput) TogglePasswordVisibility() {
	p.SetShowPassword(!p.showPassword)
}

// TextArea represents a multi-line text input component
type TextArea struct {
	*TextInput
	scrollOffset int
	lineNumbers  bool
}

// NewTextArea creates a multi-line text input component
func NewTextArea() *TextArea {
	textInput := NewTextInput()
	textInput.SetMultiline(true, 10)

	return &TextArea{
		TextInput: textInput,
	}
}

// SetLineNumbers sets whether to show line numbers
func (t *TextArea) SetLineNumbers(show bool) *TextArea {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.lineNumbers = show
	t.markDirty()
	return t
}

// ScrollUp scrolls up
func (t *TextArea) ScrollUp() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.scrollOffset > 0 {
		t.scrollOffset--
		t.markDirty()
	}
}

// ScrollDown scrolls down
func (t *TextArea) ScrollDown() {
	t.mu.Lock()
	defer t.mu.Unlock()

	lines := strings.Split(t.value, "\n")
	maxScroll := Max(0, len(lines)-t.height)

	if t.scrollOffset < maxScroll {
		t.scrollOffset++
		t.markDirty()
	}
}

// Input creates a quick text input dialog
func Input(ctx context.Context, message, placeholder string) (string, error) {
	terminal, err := NewTerminal()
	if err != nil {
		return "", err
	}
	defer terminal.Close()

	engine := NewRenderEngine()
	engine.SetTerminal(terminal)

	input := NewTextInput().
		SetMessage(message).
		SetPlaceholder(placeholder).
		SetWidth(50)

	engine.AddComponent(input)

	if err := engine.Start(ctx); err != nil {
		return "", err
	}
	defer engine.Stop()

	input.Focus()

	// 等待输入完成
	resultCh := make(chan string, 1)
	errorCh := make(chan error, 1)

	input.OnSubmit(func(value string) {
		resultCh <- value
	})

	input.OnCancel(func() {
		errorCh <- fmt.Errorf("cancelled")
	})

	// Ensure initial render
	time.Sleep(100 * time.Millisecond)

	select {
	case result := <-resultCh:
		return result, nil
	case err := <-errorCh:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Password creates a quick password input dialog
func Password(ctx context.Context, message string) (string, error) {
	terminal, err := NewTerminal()
	if err != nil {
		return "", err
	}
	defer terminal.Close()

	engine := NewRenderEngine()
	engine.SetTerminal(terminal)

	input := NewPasswordInput().
		SetMessage(message).
		SetWidth(50)

	engine.AddComponent(input)

	if err := engine.Start(ctx); err != nil {
		return "", err
	}
	defer engine.Stop()

	input.Focus()

	resultCh := make(chan string, 1)
	errorCh := make(chan error, 1)

	input.OnSubmit(func(value string) {
		resultCh <- value
	})

	input.OnCancel(func() {
		errorCh <- fmt.Errorf("cancelled")
	})

	select {
	case result := <-resultCh:
		return result, nil
	case err := <-errorCh:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
