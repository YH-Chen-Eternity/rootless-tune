//go:build !windows

package main

import "fmt"

func main() {
	fmt.Println("RootlessTune 桌面界面仅支持 Windows；核心逻辑可通过 go test ./... 测试。")
}
