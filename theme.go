package coal

// DefaultTheme represents the default theme
type DefaultTheme struct {
	name string
}

// NewDefaultTheme creates a default theme
func NewDefaultTheme() Theme {
	return &DefaultTheme{name: "default"}
}

func (t *DefaultTheme) Name() string {
	return t.name
}

func (t *DefaultTheme) Primary() Style {
	return NewStyle().Foreground(ColorCyan)
}

func (t *DefaultTheme) Secondary() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *DefaultTheme) Success() Style {
	return NewStyle().Foreground(ColorGreen)
}

func (t *DefaultTheme) Error() Style {
	return NewStyle().Foreground(ColorRed)
}

func (t *DefaultTheme) Warning() Style {
	return NewStyle().Foreground(ColorYellow)
}

func (t *DefaultTheme) Info() Style {
	return NewStyle().Foreground(ColorBlue)
}

func (t *DefaultTheme) Background() Style {
	return NewStyle().Background(ColorDefault)
}

func (t *DefaultTheme) Foreground() Style {
	return NewStyle().Foreground(ColorWhite)
}

func (t *DefaultTheme) Border() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *DefaultTheme) Focused() Style {
	return NewStyle().Foreground(ColorCyan).SetBold(true)
}

// ModernTheme represents a modern theme
type ModernTheme struct {
	name string
}

// NewModernTheme creates a modern theme
func NewModernTheme() Theme {
	return &ModernTheme{name: "modern"}
}

func (t *ModernTheme) Name() string {
	return t.name
}

func (t *ModernTheme) Primary() Style {
	return NewStyle().Foreground(ColorBrightBlue)
}

func (t *ModernTheme) Secondary() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *ModernTheme) Success() Style {
	return NewStyle().Foreground(ColorBrightGreen)
}

func (t *ModernTheme) Error() Style {
	return NewStyle().Foreground(ColorBrightRed)
}

func (t *ModernTheme) Warning() Style {
	return NewStyle().Foreground(ColorBrightYellow)
}

func (t *ModernTheme) Info() Style {
	return NewStyle().Foreground(ColorBrightCyan)
}

func (t *ModernTheme) Background() Style {
	return NewStyle().Background(ColorBlack)
}

func (t *ModernTheme) Foreground() Style {
	return NewStyle().Foreground(ColorBrightWhite)
}

func (t *ModernTheme) Border() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *ModernTheme) Focused() Style {
	return NewStyle().Foreground(ColorBrightBlue).SetBold(true).SetUnderline(true)
}

// GitHubTheme represents a GitHub-style theme
type GitHubTheme struct {
	name string
}

// NewGitHubTheme creates a GitHub theme
func NewGitHubTheme() Theme {
	return &GitHubTheme{name: "github"}
}

func (t *GitHubTheme) Name() string {
	return t.name
}

func (t *GitHubTheme) Primary() Style {
	return NewStyle().Foreground(ColorBlue)
}

func (t *GitHubTheme) Secondary() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *GitHubTheme) Success() Style {
	return NewStyle().Foreground(ColorGreen)
}

func (t *GitHubTheme) Error() Style {
	return NewStyle().Foreground(ColorRed)
}

func (t *GitHubTheme) Warning() Style {
	return NewStyle().Foreground(ColorYellow)
}

func (t *GitHubTheme) Info() Style {
	return NewStyle().Foreground(ColorCyan)
}

func (t *GitHubTheme) Background() Style {
	return NewStyle().Background(ColorWhite)
}

func (t *GitHubTheme) Foreground() Style {
	return NewStyle().Foreground(ColorBlack)
}

func (t *GitHubTheme) Border() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *GitHubTheme) Focused() Style {
	return NewStyle().Foreground(ColorBlue).SetBold(true)
}

// VSCodeTheme represents a VSCode dark theme
type VSCodeTheme struct {
	name string
}

// NewVSCodeTheme creates a VSCode theme
func NewVSCodeTheme() Theme {
	return &VSCodeTheme{name: "vscode"}
}

func (t *VSCodeTheme) Name() string {
	return t.name
}

func (t *VSCodeTheme) Primary() Style {
	return NewStyle().Foreground(ColorBrightBlue)
}

func (t *VSCodeTheme) Secondary() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *VSCodeTheme) Success() Style {
	return NewStyle().Foreground(ColorBrightGreen)
}

func (t *VSCodeTheme) Error() Style {
	return NewStyle().Foreground(ColorBrightRed)
}

func (t *VSCodeTheme) Warning() Style {
	return NewStyle().Foreground(ColorBrightYellow)
}

func (t *VSCodeTheme) Info() Style {
	return NewStyle().Foreground(ColorBrightCyan)
}

func (t *VSCodeTheme) Background() Style {
	return NewStyle().Background(ColorBlack)
}

func (t *VSCodeTheme) Foreground() Style {
	return NewStyle().Foreground(ColorBrightWhite)
}

func (t *VSCodeTheme) Border() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *VSCodeTheme) Focused() Style {
	return NewStyle().Foreground(ColorBrightBlue).SetBold(true)
}

// DraculaTheme represents a Dracula theme
type DraculaTheme struct {
	name string
}

// NewDraculaTheme creates a Dracula theme
func NewDraculaTheme() Theme {
	return &DraculaTheme{name: "dracula"}
}

func (t *DraculaTheme) Name() string {
	return t.name
}

func (t *DraculaTheme) Primary() Style {
	return NewStyle().Foreground(ColorBrightMagenta)
}

func (t *DraculaTheme) Secondary() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *DraculaTheme) Success() Style {
	return NewStyle().Foreground(ColorBrightGreen)
}

func (t *DraculaTheme) Error() Style {
	return NewStyle().Foreground(ColorBrightRed)
}

func (t *DraculaTheme) Warning() Style {
	return NewStyle().Foreground(ColorBrightYellow)
}

func (t *DraculaTheme) Info() Style {
	return NewStyle().Foreground(ColorBrightCyan)
}

func (t *DraculaTheme) Background() Style {
	return NewStyle().Background(ColorBlack)
}

func (t *DraculaTheme) Foreground() Style {
	return NewStyle().Foreground(ColorBrightWhite)
}

func (t *DraculaTheme) Border() Style {
	return NewStyle().Foreground(ColorBrightBlack)
}

func (t *DraculaTheme) Focused() Style {
	return NewStyle().Foreground(ColorBrightMagenta).SetBold(true)
}

// CustomTheme represents a custom theme builder
type CustomTheme struct {
	name       string
	primary    Style
	secondary  Style
	success    Style
	error      Style
	warning    Style
	info       Style
	background Style
	foreground Style
	border     Style
	focused    Style
}

func NewCustomTheme(name string) *CustomTheme {
	defaultTheme := NewDefaultTheme()
	return &CustomTheme{
		name:       name,
		primary:    defaultTheme.Primary(),
		secondary:  defaultTheme.Secondary(),
		success:    defaultTheme.Success(),
		error:      defaultTheme.Error(),
		warning:    defaultTheme.Warning(),
		info:       defaultTheme.Info(),
		background: defaultTheme.Background(),
		foreground: defaultTheme.Foreground(),
		border:     defaultTheme.Border(),
		focused:    defaultTheme.Focused(),
	}
}

func (t *CustomTheme) Name() string {
	return t.name
}

func (t *CustomTheme) Primary() Style {
	return t.primary
}

func (t *CustomTheme) Secondary() Style {
	return t.secondary
}

func (t *CustomTheme) Success() Style {
	return t.success
}

func (t *CustomTheme) Error() Style {
	return t.error
}

func (t *CustomTheme) Warning() Style {
	return t.warning
}

func (t *CustomTheme) Info() Style {
	return t.info
}

func (t *CustomTheme) Background() Style {
	return t.background
}

func (t *CustomTheme) Foreground() Style {
	return t.foreground
}

func (t *CustomTheme) Border() Style {
	return t.border
}

func (t *CustomTheme) Focused() Style {
	return t.focused
}

// 链式设置方法

func (t *CustomTheme) SetPrimary(style Style) *CustomTheme {
	t.primary = style
	return t
}

func (t *CustomTheme) SetSecondary(style Style) *CustomTheme {
	t.secondary = style
	return t
}

func (t *CustomTheme) SetSuccess(style Style) *CustomTheme {
	t.success = style
	return t
}

func (t *CustomTheme) SetError(style Style) *CustomTheme {
	t.error = style
	return t
}

func (t *CustomTheme) SetWarning(style Style) *CustomTheme {
	t.warning = style
	return t
}

func (t *CustomTheme) SetInfo(style Style) *CustomTheme {
	t.info = style
	return t
}

func (t *CustomTheme) SetBackground(style Style) *CustomTheme {
	t.background = style
	return t
}

func (t *CustomTheme) SetForeground(style Style) *CustomTheme {
	t.foreground = style
	return t
}

func (t *CustomTheme) SetBorder(style Style) *CustomTheme {
	t.border = style
	return t
}

func (t *CustomTheme) SetFocused(style Style) *CustomTheme {
	t.focused = style
	return t
}

func (t *CustomTheme) Build() Theme {
	return &CustomTheme{
		name:       t.name,
		primary:    t.primary,
		secondary:  t.secondary,
		success:    t.success,
		error:      t.error,
		warning:    t.warning,
		info:       t.info,
		background: t.background,
		foreground: t.foreground,
		border:     t.border,
		focused:    t.focused,
	}
}

var (
	ThemeDefault = NewDefaultTheme()
	ThemeModern  = NewModernTheme()
	ThemeGitHub  = NewGitHubTheme()
	ThemeVSCode  = NewVSCodeTheme()
	ThemeDracula = NewDraculaTheme()
)

func GetThemeByName(name string) Theme {
	switch name {
	case "default":
		return ThemeDefault
	case "modern":
		return ThemeModern
	case "github":
		return ThemeGitHub
	case "vscode":
		return ThemeVSCode
	case "dracula":
		return ThemeDracula
	default:
		return ThemeDefault
	}
}

func ListAvailableThemes() []string {
	return []string{"default", "modern", "github", "vscode", "dracula"}
}
