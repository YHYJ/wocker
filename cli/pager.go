/*
File: pager.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2024-06-30 16:06:45

Description: 分页查看过长的输出
*/

package cli

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gookit/color"
	"golang.org/x/term"
)

// PrintPaged 输出内容
//
//   - 输出内容高度超过终端高度时，进入按上下键滚动的查看模式
//   - 标准输出不是终端（例如通过管道输出）时，直接输出全部内容
//
// 参数：
//   - content: 需要输出的内容
func PrintPaged(content string) {
	// 标准输入/输出不是终端时直接输出
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		color.Println(content)
		return
	}

	// 输出内容未超过终端高度时直接输出
	terminalWidth, terminalHeight, err := term.GetSize(int(os.Stdout.Fd()))
	lines := strings.Split(content, "\n")
	if err != nil || len(lines) <= terminalHeight {
		color.Println(content)
		return
	}

	// 进入滚动查看模式
	pager := pagerModel{
		lines:  lines,
		width:  terminalWidth,
		height: terminalHeight,
	}
	if _, err := tea.NewProgram(pager, tea.WithAltScreen()).Run(); err != nil {
		color.Println(content) // 滚动模式启动失败则直接输出
	}
}

// pagerModel 滚动查看模式的状态
type pagerModel struct {
	lines  []string // 输出内容的所有行
	width  int      // 终端宽度
	height int      // 终端高度
	offset int      // 当前显示的第一行
}

// Init 初始化滚动查看模式
func (m pagerModel) Init() tea.Cmd {
	return nil
}

// Update 处理终端大小变化和按键事件
func (m pagerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.offset--
		case "down", "j":
			m.offset++
		case "pgup":
			m.offset -= m.height
		case "pgdown", " ":
			m.offset += m.height
		case "home":
			m.offset = 0
		case "end":
			m.offset = len(m.lines)
		case "q", "esc", "ctrl+c", "enter":
			return m, tea.Quit
		}
	}

	// 限制显示范围
	maxOffset := len(m.lines) - m.height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
	if m.offset < 0 {
		m.offset = 0
	}

	return m, nil
}

// View 渲染当前显示的行
func (m pagerModel) View() string {
	if m.height <= 0 {
		return ""
	}
	end := m.offset + m.height
	if end > len(m.lines) {
		end = len(m.lines)
	}
	return strings.Join(m.lines[m.offset:end], "\n")
}
