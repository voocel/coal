package coal

import (
	"context"
	"time"
)

// Component defines the base interface for all UI components
type Component interface {
	Render(ctx context.Context) string
	HandleEvent(event Event) error
	SetTheme(theme Theme)
	State() State
	SetState(state State)
}

// Engine defines the rendering engine interface
type Engine interface {
	Start(ctx context.Context) error
	Stop() error
	Render(component Component) error
	SetTerminal(terminal Terminal)
	AddComponent(component Component)
	RemoveComponent(component Component) error
}

// Terminal abstracts terminal I/O operations
type Terminal interface {
	Reader() Reader
	Writer() Writer
	Size() (width, height int, err error)
	EnableRawMode() error
	DisableRawMode() error
	Close() error
}

// Reader defines input reading interface
type Reader interface {
	Read(p []byte) (n int, err error)
	ReadKey() (Key, error)
	SetNonBlocking(nonBlocking bool) error
}

// Writer defines output writing interface
type Writer interface {
	Write(p []byte) (n int, err error)
	WriteString(s string) (n int, err error)
	Clear() error
	MoveCursor(x, y int) error
	HideCursor() error
	ShowCursor() error
}

type EventType int

const (
	EventTypeKey EventType = iota
	EventTypeResize
	EventTypeMouse
	EventTypeTimer
	EventTypeCustom
)

// Event represents a system or user event
type Event struct {
	Type      EventType
	Key       Key // Key info when Type is EventTypeKey
	Data      any // Additional event data
	Timestamp time.Time
	Source    Component
}

// Key represents a keyboard input
type Key struct {
	Name  string // Key name (e.g. "a", "enter", "escape")
	Rune  rune   // Unicode character
	Ctrl  bool   // Ctrl key pressed
	Alt   bool   // Alt key pressed
	Shift bool   // Shift key pressed
	Meta  bool   // Meta key pressed (macOS Command key)
}

type StateType int

const (
	StateInitial StateType = iota
	StateActive
	StateSubmit
	StateCancel
	StateError
	StateDisabled
)

// State represents component state
type State struct {
	Type     StateType
	Value    any
	Error    error
	Cursor   int   // Cursor position
	Selected []int // Selected item indices for multi-select components
	Focused  bool  // Whether component has focus
	Visible  bool  // Whether component is visible
	Dirty    bool  // Whether component needs re-rendering
}

// Theme defines the theming interface
type Theme interface {
	Name() string
	Primary() Style
	Secondary() Style
	Success() Style
	Error() Style
	Warning() Style
	Info() Style
	Background() Style
	Foreground() Style
	Border() Style
	Focused() Style
}

// App defines the application interface
type App interface {
	SetTheme(theme Theme) App
	AddComponent(component Component) App
	RemoveComponent(component Component) App
	Run(ctx context.Context) (any, error)
	SetTitle(title string) App
	SetSize(width, height int) App
}

type EventHandler func(event Event) error
type RenderFunc func(ctx context.Context) string
type ValidatorFunc[T any] func(value T) error
