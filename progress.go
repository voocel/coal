package coal

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// ProgressBar represents a progress bar component
type ProgressBar struct {
	mu          sync.RWMutex
	theme       Theme
	state       State
	current     int
	max         int
	width       int
	message     string
	showPercent bool
	showValue   bool
	style       string // "block", "line", "dot"
	startTime   time.Time
	updateCh    chan struct{}
	stopCh      chan struct{}
}

func NewProgressBar() *ProgressBar {
	return &ProgressBar{
		theme:       ThemeDefault,
		max:         100,
		width:       40,
		style:       "block",
		showPercent: true,
		showValue:   true,
		updateCh:    make(chan struct{}, 1),
		stopCh:      make(chan struct{}),
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

func (p *ProgressBar) SetMax(max int) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.max = max
	p.markDirty()
	return p
}

func (p *ProgressBar) SetWidth(width int) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.width = width
	p.markDirty()
	return p
}

func (p *ProgressBar) SetMessage(message string) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.message = message
	p.markDirty()
	return p
}

func (p *ProgressBar) SetStyle(style string) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.style = style
	p.markDirty()
	return p
}

func (p *ProgressBar) SetShowPercent(show bool) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.showPercent = show
	p.markDirty()
	return p
}

func (p *ProgressBar) SetShowValue(show bool) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.showValue = show
	p.markDirty()
	return p
}

func (p *ProgressBar) SetCurrent(current int) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	if current < 0 {
		current = 0
	} else if current > p.max {
		current = p.max
	}

	p.current = current
	p.state.Value = current
	p.markDirty()
	p.triggerUpdate()
	return p
}

func (p *ProgressBar) Increment(delta int) *ProgressBar {
	p.mu.Lock()
	current := p.current + delta
	p.mu.Unlock()

	return p.SetCurrent(current)
}

func (p *ProgressBar) Start(message string) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.message = message
	p.startTime = time.Now()
	p.state.Type = StateActive
	p.markDirty()
	return p
}

func (p *ProgressBar) Finish(message string) *ProgressBar {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.current = p.max
	p.message = message
	p.state.Type = StateSubmit
	p.state.Value = p.current
	p.markDirty()
	return p
}

func (p *ProgressBar) Render(ctx context.Context) string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.state.Visible {
		return ""
	}

	var result strings.Builder

	if p.message != "" {
		var messageStyle Style
		switch p.state.Type {
		case StateActive:
			messageStyle = p.theme.Primary()
		case StateSubmit:
			messageStyle = p.theme.Success()
		default:
			messageStyle = p.theme.Foreground()
		}
		result.WriteString(messageStyle.Apply(p.message))
		result.WriteString("\n")
	}

	progressBar := p.renderProgressBar()
	result.WriteString(progressBar)

	// Render statistics
	if p.showPercent || p.showValue {
		result.WriteString("\n")
		stats := p.renderStats()
		result.WriteString(stats)
	}

	return result.String()
}

func (p *ProgressBar) renderProgressBar() string {
	percentage := float64(p.current) / float64(p.max)
	if percentage > 1.0 {
		percentage = 1.0
	} else if percentage < 0.0 {
		percentage = 0.0
	}

	filled := int(float64(p.width) * percentage)
	empty := p.width - filled

	var fillChar, emptyChar string
	var fillStyle, emptyStyle Style

	switch p.style {
	case "line":
		fillChar, emptyChar = "━", "─"
	case "dot":
		fillChar, emptyChar = "●", "○"
	default: // "block"
		fillChar, emptyChar = "█", "░"
	}

	switch p.state.Type {
	case StateActive:
		fillStyle = p.theme.Primary()
		emptyStyle = p.theme.Secondary()
	case StateSubmit:
		fillStyle = p.theme.Success()
		emptyStyle = p.theme.Secondary()
	default:
		fillStyle = p.theme.Foreground()
		emptyStyle = p.theme.Secondary()
	}

	filledPart := fillStyle.Apply(strings.Repeat(fillChar, filled))
	emptyPart := emptyStyle.Apply(strings.Repeat(emptyChar, empty))

	return filledPart + emptyPart
}

func (p *ProgressBar) renderStats() string {
	var parts []string

	if p.showPercent {
		percentage := float64(p.current) / float64(p.max) * 100
		parts = append(parts, fmt.Sprintf("%.1f%%", percentage))
	}

	if p.showValue {
		parts = append(parts, fmt.Sprintf("%d/%d", p.current, p.max))
	}
	if p.state.Type == StateActive && !p.startTime.IsZero() {
		elapsed := time.Since(p.startTime)
		parts = append(parts, fmt.Sprintf("elapsed: %v", elapsed.Truncate(time.Second)))

		// Estimate remaining time
		if p.current > 0 {
			rate := float64(p.current) / elapsed.Seconds()
			remaining := time.Duration(float64(p.max-p.current) / rate * float64(time.Second))
			parts = append(parts, fmt.Sprintf("remaining: ~%v", remaining.Truncate(time.Second)))
		}
	}

	if len(parts) == 0 {
		return ""
	}

	statsText := strings.Join(parts, " | ")
	return p.theme.Secondary().Apply(statsText)
}

func (p *ProgressBar) triggerUpdate() {
	select {
	case p.updateCh <- struct{}{}:
	default:
		// Skip if channel is full
	}
}

func (p *ProgressBar) HandleEvent(event Event) error {
	// Progress bars typically don't handle user input
	return nil
}

func (p *ProgressBar) SetTheme(theme Theme) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.theme = theme
	p.markDirty()
}

func (p *ProgressBar) State() State {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.state
}

func (p *ProgressBar) SetState(state State) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.state = state
	if val, ok := state.Value.(int); ok {
		p.current = val
	}
}

func (p *ProgressBar) GetProgress() (current, max int, percentage float64) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	current = p.current
	max = p.max
	percentage = float64(current) / float64(max) * 100
	return
}

func (p *ProgressBar) markDirty() {
	p.state.Dirty = true
}

// Spinner represents a loading spinner component
type Spinner struct {
	mu       sync.RWMutex
	theme    Theme
	state    State
	message  string
	style    string // "dot", "line", "circle", "square"
	frames   []string
	frameIdx int
	interval time.Duration
	ticker   *time.Ticker
	stopCh   chan struct{}
	running  bool
}

func NewSpinner() *Spinner {
	return &Spinner{
		theme:    ThemeDefault,
		style:    "dot",
		interval: time.Millisecond * 100,
		stopCh:   make(chan struct{}),
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

func (s *Spinner) SetMessage(message string) *Spinner {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.message = message
	s.markDirty()
	return s
}

func (s *Spinner) SetStyle(style string) *Spinner {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.style = style
	s.updateFrames()
	s.markDirty()
	return s
}

func (s *Spinner) SetInterval(interval time.Duration) *Spinner {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.interval = interval
	if s.running {
		s.restartAnimation()
	}
	return s
}

func (s *Spinner) updateFrames() {
	switch s.style {
	case "line":
		s.frames = []string{"|", "/", "-", "\\"}
	case "circle":
		s.frames = []string{"◐", "◓", "◑", "◒"}
	case "square":
		s.frames = []string{"▖", "▘", "▝", "▗"}
	case "arrow":
		s.frames = []string{"←", "↖", "↑", "↗", "→", "↘", "↓", "↙"}
	default: // "dot"
		s.frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	}
	s.frameIdx = 0
}

func (s *Spinner) Start(message string) *Spinner {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return s
	}

	s.message = message
	s.state.Type = StateActive
	s.updateFrames()
	s.running = true
	s.markDirty()

	s.ticker = time.NewTicker(s.interval)
	go s.animate()

	return s
}

func (s *Spinner) Stop(message string, success bool) *Spinner {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return s
	}

	s.running = false
	s.message = message

	if success {
		s.state.Type = StateSubmit
	} else {
		s.state.Type = StateCancel
	}

	s.markDirty()

	// Stop animation - order matters
	if s.ticker != nil {
		s.ticker.Stop()
		s.ticker = nil
	}

	// Close stop channel, prevent double close
	select {
	case <-s.stopCh:
	default:
		close(s.stopCh)
	}

	// Recreate stop channel for next use
	s.stopCh = make(chan struct{})

	return s
}

func (s *Spinner) animate() {
	defer func() {
		if r := recover(); r != nil {
			// Prevent panic from crashing the program
			return
		}
	}()

	for {
		select {
		case <-s.stopCh:
			return
		case <-s.ticker.C:
			s.mu.Lock()
			if s.running && s.ticker != nil {
				s.frameIdx = (s.frameIdx + 1) % len(s.frames)
				s.markDirty()
			}
			s.mu.Unlock()
		}
	}
}

func (s *Spinner) restartAnimation() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.ticker = time.NewTicker(s.interval)
}

func (s *Spinner) Render(ctx context.Context) string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.state.Visible {
		return ""
	}

	var result strings.Builder

	var frame string
	var frameStyle Style

	if s.state.Type == StateActive && len(s.frames) > 0 {
		frame = s.frames[s.frameIdx]
		frameStyle = s.theme.Primary()
	} else if s.state.Type == StateSubmit {
		frame = "✓"
		frameStyle = s.theme.Success()
	} else if s.state.Type == StateCancel {
		frame = "✗"
		frameStyle = s.theme.Error()
	} else {
		frame = "○"
		frameStyle = s.theme.Secondary()
	}

	result.WriteString(frameStyle.Apply(frame))
	if s.message != "" {
		result.WriteString(" ")
		messageStyle := s.theme.Foreground()
		result.WriteString(messageStyle.Apply(s.message))
	}

	return result.String()
}

func (s *Spinner) HandleEvent(event Event) error {
	// Spinners typically don't handle user input
	return nil
}

func (s *Spinner) SetTheme(theme Theme) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.theme = theme
	s.markDirty()
}

func (s *Spinner) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.state
}

func (s *Spinner) SetState(state State) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = state
}

func (s *Spinner) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.running
}

func (s *Spinner) markDirty() {
	s.state.Dirty = true
}

// LoadingIndicator represents a composite loading indicator
type LoadingIndicator struct {
	mu           sync.RWMutex
	theme        Theme
	state        State
	spinner      *Spinner
	progress     *ProgressBar
	message      string
	showProgress bool
	current      int
	max          int
}

func NewLoadingIndicator() *LoadingIndicator {
	return &LoadingIndicator{
		theme:        ThemeDefault,
		spinner:      NewSpinner(),
		progress:     NewProgressBar(),
		showProgress: false,
		state: State{
			Type:    StateInitial,
			Visible: true,
		},
	}
}

func (l *LoadingIndicator) SetMessage(message string) *LoadingIndicator {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.message = message
	l.spinner.SetMessage(message)
	l.progress.SetMessage(message)
	l.markDirty()
	return l
}

func (l *LoadingIndicator) SetShowProgress(show bool) *LoadingIndicator {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.showProgress = show
	l.markDirty()
	return l
}

func (l *LoadingIndicator) SetProgress(current, max int) *LoadingIndicator {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.current = current
	l.max = max
	l.progress.SetCurrent(current).SetMax(max)
	l.markDirty()
	return l
}

func (l *LoadingIndicator) Start(message string) *LoadingIndicator {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.message = message
	l.state.Type = StateActive
	l.spinner.Start(message)
	l.progress.Start(message)
	l.markDirty()
	return l
}

func (l *LoadingIndicator) Stop(message string, success bool) *LoadingIndicator {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.message = message

	if success {
		l.state.Type = StateSubmit
	} else {
		l.state.Type = StateCancel
	}

	l.spinner.Stop(message, success)
	if success {
		l.progress.Finish(message)
	}
	l.markDirty()
	return l
}

func (l *LoadingIndicator) Render(ctx context.Context) string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if !l.state.Visible {
		return ""
	}

	if l.showProgress && l.max > 0 {
		return l.progress.Render(ctx)
	} else {
		return l.spinner.Render(ctx)
	}
}

func (l *LoadingIndicator) HandleEvent(event Event) error {
	// Loading indicators typically don't handle user input
	return nil
}

func (l *LoadingIndicator) SetTheme(theme Theme) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.theme = theme
	l.spinner.SetTheme(theme)
	l.progress.SetTheme(theme)
	l.markDirty()
}

func (l *LoadingIndicator) State() State {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.state
}

func (l *LoadingIndicator) SetState(state State) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.state = state
}

func (l *LoadingIndicator) markDirty() {
	l.state.Dirty = true
}

// Convenience functions

// ShowProgress displays a progress bar dialog with inline mode to avoid screen clearing issues
func ShowProgress(ctx context.Context, message string, max int, work func(func(int))) error {
	fmt.Printf("%s\n", message)

	current := 0
	maxVal := max
	if maxVal <= 0 {
		maxVal = 100
	}

	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	errCh := make(chan error, 1)

	updateProgress := func(newCurrent int) {
		current = newCurrent
		if current > maxVal {
			current = maxVal
		}

		percentage := float64(current) / float64(maxVal)
		barWidth := 50
		filled := int(float64(barWidth) * percentage)
		empty := barWidth - filled

		bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
		fmt.Printf("\r%s %.1f%% | %d/%d", bar, percentage*100, current, maxVal)
	}

	// Progress animation goroutine
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
			}
		}
	}()

	// Execute work
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errCh <- fmt.Errorf("work function panicked: %v", r)
				return
			}
			close(doneCh)
		}()
		work(updateProgress)
	}()

	var result error
	select {
	case <-doneCh:
		close(stopCh)
		updateProgress(maxVal) // Ensure 100% is shown
		fmt.Printf(" - Complete!\n")
	case err := <-errCh:
		close(stopCh)
		fmt.Printf(" - Error: %v\n", err)
		result = err
	case <-ctx.Done():
		close(stopCh)
		fmt.Printf(" - Cancelled\n")
		result = ctx.Err()
	}

	return result
}

// ShowSpinner displays a spinner dialog using inline mode
func ShowSpinner(ctx context.Context, message string, work func()) error {
	return ShowSpinnerInline(ctx, message, work)
}

// ShowSpinnerInline displays an inline spinner without clearing the screen
func ShowSpinnerInline(ctx context.Context, message string, work func()) error {
	spinner := NewSpinner().SetMessage(message)

	fmt.Print("\r")

	spinner.Start(message)

	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	errCh := make(chan error, 1)

	go func() {
		frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		i := 0
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				fmt.Printf("\r%s %s", frames[i%len(frames)], message)
				i++
			}
		}
	}()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				errCh <- fmt.Errorf("work function panicked: %v", r)
				return
			}
			close(doneCh)
		}()
		work()
	}()

	var result error
	select {
	case <-doneCh:
		close(stopCh)
		fmt.Printf("\r%s - Done!%s\n", message, strings.Repeat(" ", 10))
	case err := <-errCh:
		close(stopCh)
		fmt.Printf("\r%s - Error: %v%s\n", message, err, strings.Repeat(" ", 10))
		result = err
	case <-ctx.Done():
		close(stopCh)
		fmt.Printf("\r%s - Cancelled%s\n", message, strings.Repeat(" ", 10))
		result = ctx.Err()
	}

	return result
}

func RunTaskSequence(ctx context.Context, tasks []Task) error {
	fmt.Println("Starting task sequence...")
	fmt.Println()

	for i, task := range tasks {
		fmt.Printf("[%d/%d] ", i+1, len(tasks))
		err := ShowSpinnerInline(ctx, task.Name, task.Work)
		if err != nil {
			fmt.Printf("\nTask sequence failed at step %d: %v\n", i+1, err)
			return err
		}
	}

	fmt.Println()
	fmt.Println("All tasks completed successfully!")
	return nil
}

type Task struct {
	Name string
	Work func()
}
