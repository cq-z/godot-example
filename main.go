package main

import (
	"github.com/cq-z/void/godot-dome/game/internal/infra/di"
	_ "github.com/cq-z/void/godot-dome/game/internal/ui/user"
	"graphics.gd/startup"
)

func main() {
	//添加模块
	di.Modules = append(di.Modules, &Module{})
	startup.Scene()
}
