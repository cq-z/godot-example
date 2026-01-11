package main

import (
	"flamingo.me/dingo"
	"github.com/cq-z/void/godot-dome/game/internal/infra/config"
	"github.com/spf13/viper"
)

type Module struct{}

// Configure module
func (m *Module) Configure(injector *dingo.Injector) {
	injector.Bind(new(viper.Viper)).ToProvider(config.NewConfig)
}

// Depends on other modules
func (m *Module) Depends() []dingo.Module {
	return []dingo.Module{}
}
