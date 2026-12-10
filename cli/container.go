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
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/docker/docker/api/types"
	"github.com/gookit/color"
	"github.com/yhyj/wocker/general"
)

// containerIDMinViewLength 用于显示 container ID 的字符串的最小长度
const containerIDMinViewLength = 6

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
	blockSizes := []int{}                                                         // 每个 container 占用的行数
	for _, container := range containers {
		var names []string // container 名称
		for _, name := range container.Names {
			names = append(names, strings.TrimPrefix(name, "/"))
		}
		// 组装行数据，多端口时每个端口单独一行，其余列在端口块中间行显示以纵向居中
		ports := containerPorts(container.Ports)
		if len(ports) == 0 {
			ports = []string{""}
		}
		middleIndex := (len(ports) - 1) / 2 // 端口块的中间行
		for index, port := range ports {
			if index == middleIndex {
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
		blockSizes = append(blockSizes, len(ports))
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

	// 在不同 container 之间插入分隔线，同一 container 的多个端口之间不插入
	if len(blockSizes) > 1 {
		tableLines := strings.Split(strings.TrimSuffix(dataTable.String(), "\n"), "\n")
		// 表格行数 = 上边框 + 表头 + 表头分隔线 + 数据行 + 下边框
		if len(tableLines) == len(tableData)+4 {
			renderedLines := append([]string{}, tableLines[:3]...)
			rowIndex := 3
			for index, blockSize := range blockSizes {
				renderedLines = append(renderedLines, tableLines[rowIndex:rowIndex+blockSize]...)
				rowIndex += blockSize
				if index < len(blockSizes)-1 {
					renderedLines = append(renderedLines, tableLines[2]) // 复用表头分隔线（同为紫色边框样式）
				}
			}
			renderedLines = append(renderedLines, tableLines[rowIndex:]...)
			PrintPaged(strings.Join(renderedLines, "\n"))
			return
		}
	}

	PrintPaged(dataTable.String())
}

// shortContainerID 获取 container ID 的短格式
//
// 参数：
//   - id: container ID
//
// 返回：
//   - 截取前 containerIDMinViewLength 位的 container ID
func shortContainerID(id string) string {
	if len(id) <= containerIDMinViewLength {
		return id
	}
	return id[:containerIDMinViewLength]
}

// portKey 端口映射的唯一标识
type portKey struct {
	PublicPort  uint16 // 公网端口
	PrivatePort uint16 // 容器端口
	Type        string // 协议
}

// containerPort 单条端口映射
type containerPort struct {
	PublicPort  uint16 // 公网端口
	PrivatePort uint16 // 容器端口
	Type        string // 协议
	IP          string // 绑定地址
}

// containerPorts 获取 container 的端口映射信息
//
//   - 同一端口映射同时绑定 IPv4 和 IPv6 通配地址时合并为 '*'，避免同一端口占两行
//   - 端口映射按公网端口、容器端口、协议、绑定地址排序，保证输出稳定
//
// 参数：
//   - ports: container 端口映射列表
//
// 返回：
//   - 每个端口映射一条形如 '127.0.0.1:8090->8090/tcp' 的映射信息
func containerPorts(ports []types.Port) []string {
	hosts := make(map[portKey]map[string]bool) // 端口映射的绑定地址集合
	for _, port := range ports {
		key := portKey{PublicPort: port.PublicPort, PrivatePort: port.PrivatePort, Type: port.Type}
		if _, ok := hosts[key]; !ok {
			hosts[key] = make(map[string]bool)
		}
		if port.PublicPort != 0 {
			hosts[key][port.IP] = true
		}
	}

	// 汇总端口映射
	var portList []containerPort
	for key, addresses := range hosts {
		if key.PublicPort == 0 { // 未发布端口
			portList = append(portList, containerPort{PrivatePort: key.PrivatePort, Type: key.Type})
			continue
		}
		if addresses["0.0.0.0"] && addresses["::"] { // IPv4 和 IPv6 通配地址合并
			portList = append(portList, containerPort{PublicPort: key.PublicPort, PrivatePort: key.PrivatePort, Type: key.Type, IP: "*"})
			continue
		}
		for address := range addresses {
			portList = append(portList, containerPort{PublicPort: key.PublicPort, PrivatePort: key.PrivatePort, Type: key.Type, IP: address})
		}
	}

	// 排序保证输出稳定
	sort.Slice(portList, func(i, j int) bool {
		if portList[i].PublicPort != portList[j].PublicPort {
			return portList[i].PublicPort < portList[j].PublicPort
		}
		if portList[i].PrivatePort != portList[j].PrivatePort {
			return portList[i].PrivatePort < portList[j].PrivatePort
		}
		if portList[i].Type != portList[j].Type {
			return portList[i].Type < portList[j].Type
		}
		return portList[i].IP < portList[j].IP
	})

	var portMapping []string // 端口映射信息
	for _, port := range portList {
		if port.PublicPort == 0 {
			portMapping = append(portMapping, color.Sprintf("%d/%s", port.PrivatePort, port.Type))
			continue
		}
		hostPort := net.JoinHostPort(port.IP, color.Sprintf("%d", port.PublicPort))
		portMapping = append(portMapping, color.Sprintf("%s->%d/%s", hostPort, port.PrivatePort, port.Type))
	}
	return portMapping
}
