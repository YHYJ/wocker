/*
File: container.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2024-06-30 13:52:44

Description: 子命令 'container' 的实现
*/

package cli

import (
	"net"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/docker/docker/api/types"
	"github.com/gookit/color"
	"github.com/yhyj/wocker/general"
)

// ListContainers 输出所有 container 的信息
func ListContainers() {
	// 获取 container 列表
	containers, err := general.ListContainers()
	if err != nil {
		fileName, lineNo := general.GetCallerInfo()
		color.Printf("%s %s %s\n", general.DangerText(general.ErrorInfoFlag), general.SecondaryText("[", fileName, ":", lineNo+1, "]"), err)
		return
	}

	tableHeader := []string{"ID", "Image", "Created", "Status", "Ports", "Names"} // 表头
	tableData := [][]string{}                                                     // 表数据
	rowData := []string{}                                                         // 行数据
	for _, container := range containers {
		var names []string // container 名称
		for _, name := range container.Names {
			names = append(names, strings.TrimPrefix(name, "/"))
		}
		// 组装行数据，多端口时每个端口单独一行
		ports := containerPorts(container.Ports)
		if len(ports) == 0 {
			ports = []string{""}
		}
		for index, port := range ports {
			if index == 0 {
				rowData = []string{
					shortContainerID(container.ID),
					container.Image,
					general.UnixTime2TimeString(container.Created),
					container.Status,
					port,
					strings.Join(names, ", "),
				}
			} else {
				rowData = []string{"", "", "", "", port, ""}
			}
			tableData = append(tableData, rowData)
		}
	}

	dataTable := table.New()                                // 创建一个表格
	dataTable.Border(lipgloss.RoundedBorder())              // 设置表格边框
	dataTable.BorderStyle(general.BorderStyle)              // 设置表格边框样式
	dataTable.StyleFunc(func(row, col int) lipgloss.Style { // 按位置设置单元格样式
		var style lipgloss.Style

		if row == 0 {
			return general.HeaderStyle // 第一行为表头
		}

		return style
	})

	dataTable.Headers(tableHeader...) // 设置表头
	dataTable.Rows(tableData...)      // 设置单元格

	color.Println(dataTable)
}

// shortContainerID 获取 container ID 的短格式
//
// 参数：
//   - id: container ID
//
// 返回：
//   - 截取前 idMinViewLength 位的 container ID
func shortContainerID(id string) string {
	if len(id) <= idMinViewLength {
		return id
	}
	return id[:idMinViewLength]
}

// containerPorts 获取 container 的端口映射信息
//
// 参数：
//   - ports: container 端口映射列表
//
// 返回：
//   - 每个端口一条形如 '127.0.0.1:8090->8090/tcp' 的映射信息
func containerPorts(ports []types.Port) []string {
	var portMapping []string // 端口映射信息
	for _, port := range ports {
		if port.PublicPort != 0 {
			hostPort := net.JoinHostPort(port.IP, color.Sprintf("%d", port.PublicPort))
			portMapping = append(portMapping, color.Sprintf("%s->%d/%s", hostPort, port.PrivatePort, port.Type))
		} else {
			portMapping = append(portMapping, color.Sprintf("%d/%s", port.PrivatePort, port.Type))
		}
	}
	return portMapping
}
