# Coal: 现代 Go 终端 UI 库

[English](README.md) | 中文

使用可组合组件和实时流式支持构建美观的交互式命令行应用程序。

```go
package main

import (
    "context"
    "github.com/voocel/coal"
)

func main() {
    ctx := context.Background()
    
    // 获取用户输入
    name, _ := coal.Input(ctx, "您的姓名是？", "请输入姓名...")
    
    // 显示进度
    coal.ShowProgress(ctx, "处理中", 100, func(update func(int)) {
        // 您的工作逻辑
        for i := 0; i <= 100; i += 10 {
            update(i)
        }
    })
    
    // 显示样式化结果
    message := coal.NewTextDisplay().
        SetText("欢迎，" + name + "！").
        SetPrefix("成功: ").
        SetStyle(coal.NewStyle().Foreground(coal.ColorGreen))
    
    fmt.Print(message.Render(ctx))
}
```

**就是这样。** 无需复杂设置，无需事件循环管理，无需手动渲染。只需创建组件，它们就能工作。

[![Go Version](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/voocel/coal)](https://goreportcard.com/report/github.com/voocel/coal)

## 为什么选择 Coal？

在 Go 中构建终端 UI 通常很复杂。您需要：

1. 处理原始终端输入/输出
2. 管理屏幕渲染和更新
3. 实现组件状态管理
4. 处理终端大小变化
5. 处理并发用户交互

**Coal 通过简单的基于组件的 API 处理所有这些：**

<table>
<tr>
<td><b>不使用 Coal</b></td>
<td><b>使用 Coal</b></td>
</tr>
<tr>
<td>

```go
// 设置原始终端模式
oldState, _ := term.MakeRaw(int(os.Stdin.Fd()))
defer term.Restore(int(os.Stdin.Fd()), oldState)

// 清屏
fmt.Print("\033[2J\033[H")

// 手动绘制输入框
fmt.Print("┌─────────────────┐\n")
fmt.Print("│ 输入姓名:       │\n") 
fmt.Print("│                 │\n")
fmt.Print("└─────────────────┘\n")

// 逐字符处理输入
var input string
for {
    var b [1]byte
    os.Stdin.Read(b[:])
    if b[0] == 13 { // 回车
        break
    }
    if b[0] == 127 { // 退格
        if len(input) > 0 {
            input = input[:len(input)-1]
            // 重绘所有内容...
        }
        continue
    }
    input += string(b[0])
    // 重绘所有内容...
}
```

</td>
<td>

```go
name, err := coal.Input(ctx, 
    "您的姓名是？", 
    "请输入姓名...")

// 就是这样！包含完整的编辑支持
```

</td>
</tr>
</table>

## 秒级安装

```bash
go get github.com/voocel/coal@latest
```

## AI 应用的实时流式支持

完美适配 LLM 集成，内置流式支持：

```go
// 实时 AI 响应流式输出
stream := coal.NewAIRealTimeStream()
stream.Start()

// 每当从 LLM API 收到 token 时
for token := range llmTokens {
    stream.Append(token)  // 立即显示
}

stream.Complete()
```

适用于任何流式 API：

```go
// OpenAI 流式示例
stream := coal.NewAIRealTimeStream()
stream.Start()

resp, _ := client.CreateChatCompletionStream(ctx, req)
for {
    response, err := resp.Recv()
    if err == io.EOF {
        break
    }
    stream.Append(response.Choices[0].Delta.Content)
}
stream.Complete()
```

## 生产就绪的组件

### 输入组件

```go
// 带验证的文本输入
input := coal.NewTextInput().
    SetMessage("输入邮箱:").
    SetPlaceholder("user@example.com").
    SetValidator(validateEmail).
    SetWidth(50)

// 密码输入
password := coal.NewPasswordInput().
    SetMessage("密码:").
    SetShowPassword(false)

// 多行文本区域
textarea := coal.NewTextArea().
    SetMessage("描述:").
    SetSize(60, 8).
    SetLineNumbers(true)
```

### 选择组件

```go
// 单项选择
options := []coal.Option[string]{
    {Value: "go", Label: "Go", Hint: "快速可靠"},
    {Value: "rust", Label: "Rust", Hint: "内存安全"},
}

selected, _ := coal.SelectOption(ctx, "选择语言:", options)

// 多项选择
tools, _ := coal.MultiSelectOptions(ctx, "选择工具:", toolOptions)
```

### 进度组件

```go
// 进度条
coal.ShowProgress(ctx, "处理文件中", 100, func(update func(int)) {
    // 您的工作逻辑
})

// 加载器
coal.ShowSpinner(ctx, "加载数据中", func() {
    // 您的工作逻辑
})

// 任务序列
tasks := []coal.Task{
    {"初始化", func() { /* 工作 */ }},
    {"处理", func() { /* 工作 */ }},
    {"完成", func() { /* 工作 */ }},
}
coal.RunTaskSequence(ctx, tasks)
```

### 布局组件

```go
// 带边框的容器
container := coal.NewContainer().
    SetTitle("用户资料").
    SetBorder(true).
    SetRounded(true).
    AddChild(userInfo).
    AddChild(statusDisplay)

// 垂直堆叠
vstack := coal.NewVStack().
    SetSpacing(1).
    AddChild(header).
    AddChild(content).
    AddChild(footer)

// 分割布局
split := coal.NewSplit().
    SetLeft(sidebar).
    SetRight(mainContent).
    SetRatio(0.3)
```

## 主题和样式

内置主题，完全可定制：

```go
// 内置主题
coal.ThemeDefault
coal.ThemeModern  
coal.ThemeGitHub
coal.ThemeVSCode
coal.ThemeDracula

// 自定义样式
style := coal.NewStyle().
    Foreground(coal.ColorBlue).
    Background(coal.ColorYellow).
    SetBold(true)

text := coal.NewTextDisplay().
    SetText("自定义样式文本").
    SetStyle(style)
```

## 架构

Coal 使用事件驱动架构和高性能渲染：

- **60fps 差分渲染** - 仅更新已更改的内容
- **线程安全组件** - 并发使用安全
- **内存优化** - 对象池和缓冲区重用
- **上下文感知** - 完整的 context.Context 支持用于取消

```
组件 → 渲染引擎 → 终端 I/O
  ↑        ↑         ↓
  └── 事件系统 ←───────┘
```

## 系统要求

- Go 1.24 或更高版本
- 真实终端环境（Terminal.app、命令提示符、SSH 等）
- 不支持：IDE 输出面板、非交互式环境

## 示例

### 基础 CLI 工具

```go
func main() {
    ctx := context.Background()
    
    display := coal.NewTextDisplay().
        SetText("服务器状态: 运行中").
        SetPrefix("状态: ").
        SetStyle(coal.NewStyle().Foreground(coal.ColorGreen))
    
    fmt.Print(display.Render(ctx))
}
```

### 交互式表单

```go
func collectUserInfo(ctx context.Context) {
    name, _ := coal.Input(ctx, "姓名:", "请输入您的姓名")
    
    languages := []coal.Option[string]{
        {Value: "go", Label: "Go"},
        {Value: "python", Label: "Python"},
        {Value: "rust", Label: "Rust"},
    }
    
    lang, _ := coal.SelectOption(ctx, "喜欢的语言:", languages)
    
    // 处理结果...
}
```

### AI 聊天界面

```go
func chatInterface() {
    // 用户输入
    userMsg := coal.NewUserMessage("这是如何工作的？")
    fmt.Print(userMsg.Render(ctx))
    
    // AI 流式响应
    aiStream := coal.NewAIRealTimeStream()
    aiStream.Start()
    
    // 从您的 LLM API 流式传输
    for token := range llmResponse {
        aiStream.Append(token)
    }
    
    aiStream.Complete()
}
```

## 性能

专为复杂终端应用程序优化：

- **< 1ms 渲染时间** 适用于典型组件
- **< 5MB 内存使用** 适用于复杂 UI
- **支持 1000+ 组件** 在单个应用程序中
- **60fps 流畅动画** 和实时更新

## 使用场景

Coal 专为现代终端应用程序设计：

- CLI 工具和实用程序
- 开发环境
- AI 助手和聊天界面
- 监控仪表板
- 交互式安装程序

## 贡献

我们欢迎贡献！请查看我们的[贡献指南](CONTRIBUTING.md)了解详情。

### 开发

```bash
git clone https://github.com/voocel/coal.git
cd coal
go mod tidy
go test ./...

# 运行示例
go run examples/basic/main.go
```

## 许可证

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

<p align="center">
使用 Go 为现代终端构建。受 <a href="https://clack.cc/">Clack</a> 和 <a href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a> 启发。
</p>
