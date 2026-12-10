/*
File: pager.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2024-06-30 16:06:45

Description: 分页查看过长的输出
*/

package cli

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/gookit/color"
	"golang.org/x/term"
)

const (
	enterAltScreen = "\x1b[?1049h" // 进入备用屏幕
	exitAltScreen  = "\x1b[?1049l" // 退出备用屏幕
	hideCursor     = "\x1b[?25l"   // 隐藏光标
	showCursor     = "\x1b[?25h"   // 显示光标
)

// PrintPaged 输出内容
//
//   - 输出内容高度超过终端高度时，进入按上下键滚动的查看模式
//   - 标准输入/输出不是终端（例如通过管道输出）时，直接输出全部内容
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
	viewer := &pagerModel{
		lines:  lines,
		width:  terminalWidth,
		height: terminalHeight,
	}
	fmt.Print(enterAltScreen, hideCursor)
	_, err = tea.NewProgram(viewer, tea.WithoutRenderer()).Run()
	fmt.Print(showCursor, exitAltScreen)
	if err != nil {
		color.Println(content) // 滚动模式启动失败则直接输出
	}
}

// pagerModel 滚动查看模式的状态
type pagerModel struct {
	lines       []string // 输出内容的所有行
	width       int      // 终端宽度
	height      int      // 终端高度
	offset      int      // 当前显示的第一行
	drawnOffset int      // 屏幕上已显示的第一行
}

// Init 初始化滚动查看模式，绘制首屏
func (m *pagerModel) Init() tea.Cmd {
	m.drawFull()
	return nil
}

// Update 处理终端大小变化和按键事件
func (m *pagerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.clamp()
		m.drawFull()
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			m.offset--
		case "down":
			m.offset++
		case "pgup":
			m.offset -= m.height
		case "pgdown":
			m.offset += m.height
		case "home":
			m.offset = 0
		case "end":
			m.offset = len(m.lines)
		case "q", "esc", "ctrl+c", "enter":
			return m, tea.Quit
		default:
			// 一次读到多个可打印字符（快速输入或粘贴）时逐字符处理
			if msg.Type == tea.KeyRunes {
				for _, char := range msg.Runes {
					switch char {
					case 'q':
						return m, tea.Quit
					case 'j':
						m.offset++
					case 'k':
						m.offset--
					case ' ':
						m.offset += m.height
					}
				}
			}
		}
	}

	m.clamp()
	m.draw()
	return m, nil
}

// View 返回空内容，滚动查看模式自行绘制
func (m *pagerModel) View() string {
	return ""
}

// clamp 限制当前显示范围
func (m *pagerModel) clamp() {
	maxOffset := len(m.lines) - m.height
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

// draw 按滚动方向移动屏幕内容，只重绘新进入屏幕的行
func (m *pagerModel) draw() {
	if m.offset == m.drawnOffset {
		return
	}
	delta := m.offset - m.drawnOffset
	if delta >= m.height || delta <= -m.height {
		m.drawFull()
		return
	}

	var builder strings.Builder
	if delta > 0 { // 内容上移，重绘底部 delta 行
		builder.WriteString(fmt.Sprintf("\x1b[%dS", delta))
		for row := m.height - delta; row < m.height; row++ {
			builder.WriteString(fmt.Sprintf("\x1b[%d;1H\x1b[K", row+1))
			builder.WriteString(m.visibleLine(m.offset + row))
		}
	} else { // 内容下移，重绘顶部 -delta 行
		builder.WriteString(fmt.Sprintf("\x1b[%dT", -delta))
		for row := range -delta {
			builder.WriteString(fmt.Sprintf("\x1b[%d;1H\x1b[K", row+1))
			builder.WriteString(m.visibleLine(m.offset + row))
		}
	}
	_, _ = os.Stdout.WriteString(builder.String())
	m.drawnOffset = m.offset
}

// drawFull 重绘整个屏幕
func (m *pagerModel) drawFull() {
	var builder strings.Builder
	for row := range m.height {
		builder.WriteString(fmt.Sprintf("\x1b[%d;1H\x1b[K", row+1))
		builder.WriteString(m.visibleLine(m.offset + row))
	}
	_, _ = os.Stdout.WriteString(builder.String())
	m.drawnOffset = m.offset
}

// visibleLine 返回指定行按终端宽度截断后的内容
//
// 参数：
//   - index: 行号
//
// 返回：
//   - 截断后的行内容
func (m *pagerModel) visibleLine(index int) string {
	if index < 0 || index >= len(m.lines) {
		return ""
	}
	line := m.lines[index]
	// 预留最后一列，避免换行pending导致屏幕滚动
	if m.width > 1 {
		line = ansi.Truncate(line, m.width-1, "")
	}
	return line
}
