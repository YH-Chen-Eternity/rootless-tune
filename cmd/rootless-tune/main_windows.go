//go:build windows

package main

import (
	"github.com/lxn/walk"

	"github.com/YH-Chen-Eternity/rootless-tune/ui"
)

func main() {
	if err := ui.Run(); err != nil {
		walk.MsgBox(nil, "RootlessTune", "启动失败："+err.Error(), walk.MsgBoxIconError|walk.MsgBoxOK)
	}
}
