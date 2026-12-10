/*
File: table.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2024-06-30 16:06:45

Description: 表格渲染
*/

package cli

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss/table"
	"github.com/yhyj/wocker/general"
)

// ansiEscapeRegex ANSI 转义序列
var ansiEscapeRegex = regexp.MustCompile("\x1b\\[[0-9;]*m")

// renderTableWithSeparators 渲染表格，并在数据块之间插入分隔线
//
//   - 表格内部的横竖分隔线使用淡紫色，左右外边框保持紫色，表头不处理
//
// 参数：
//   - dataTable: 表格
//   - blockSizes: 每个数据块包含的行数
//
// 返回：
//   - 渲染结果
func renderTableWithSeparators(dataTable *table.Table, blockSizes []int) string {
	tableString := strings.TrimSuffix(dataTable.String(), "\n")
	tableLines := strings.Split(tableString, "\n")

	// 表格行数 = 上边框 + 表头 + 表头分隔线 + 数据行 + 下边框
	totalRows := 0
	for _, blockSize := range blockSizes {
		totalRows += blockSize
	}
	if len(tableLines) != totalRows+4 {
		return tableString
	}

	separatorLine := recolorSeparatorLine(ansiEscapeRegex.ReplaceAllString(tableLines[2], ""))

	renderedLines := append([]string{}, tableLines[:3]...)
	rowIndex := 3
	for index, blockSize := range blockSizes {
		for _, line := range tableLines[rowIndex : rowIndex+blockSize] {
			renderedLines = append(renderedLines, recolorDataLine(line))
		}
		rowIndex += blockSize
		if index < len(blockSizes)-1 {
			renderedLines = append(renderedLines, separatorLine)
		}
	}
	renderedLines = append(renderedLines, tableLines[rowIndex:]...)

	return strings.Join(renderedLines, "\n")
}

// recolorDataLine 将数据行内部的竖线改为淡紫色，左右外边框保持紫色
//
// 参数：
//   - line: 表格数据行
//
// 返回：
//   - 重新着色后的行
func recolorDataLine(line string) string {
	cells := strings.Split(ansiEscapeRegex.ReplaceAllString(line, ""), "│")
	if len(cells) < 3 {
		return line
	}

	var builder strings.Builder
	builder.WriteString(general.BorderStyle.Render("│")) // 左边框
	for index := 1; index < len(cells)-1; index++ {
		builder.WriteString(cells[index])
		if index < len(cells)-2 {
			builder.WriteString(general.SeparatorStyle.Render("│")) // 内部竖线
		}
	}
	builder.WriteString(general.BorderStyle.Render("│")) // 右边框

	return builder.String()
}

// recolorSeparatorLine 将分隔线两端改为紫色、中间改为淡紫色
//
// 参数：
//   - line: 分隔线
//
// 返回：
//   - 重新着色后的分隔线
func recolorSeparatorLine(line string) string {
	runes := []rune(line)
	if len(runes) < 3 {
		return line
	}

	return general.BorderStyle.Render(string(runes[0])) +
		general.SeparatorStyle.Render(string(runes[1:len(runes)-1])) +
		general.BorderStyle.Render(string(runes[len(runes)-1]))
}
