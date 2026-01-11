package di

import (
	"reflect"

	"flamingo.me/dingo"
	"graphics.gd/classdb"
	"graphics.gd/classdb/Node"
)

var Modules []dingo.Module

func init() {
	classdb.Register[DI]()
}

type DI struct {
	Node.Singleton[DI]
	injector *dingo.Injector
}

// todo
// According to the scene switch, inject the sub-container,
// exit the scene when the gc sub-scene container
func (g *DI) GetContainer() (*dingo.Injector, error) {
	if g.injector == nil {
		injector, err := dingo.NewInjector(Modules...)
		if err != nil {
			return nil, err
		}
		g.injector = injector
	}
	return g.injector, nil
}

func GetInstanceForInjector[T any](container *DI, t T) (T, error) {
	injector, err := container.GetContainer()
	if err != nil {
		return *new(T), err
	}
	var instance interface{}
	if reflect.TypeOf(t) == nil {
		instance, err = injector.GetInstance(&t)
	} else {
		instance, err = injector.GetInstance(t)
	}
	if err != nil {
		return t, err
	}
	return instance.(T), nil
}

func GetAnnotatedInstanceForInjector[T any](container *DI, t T, key string) (T, error) {
	injector, err := container.GetContainer()
	if err != nil {
		return *new(T), err
	}
	var instance interface{}
	if reflect.TypeOf(t) == nil {
		instance, err = injector.GetAnnotatedInstance(&t, key)
	} else {
		instance, err = injector.GetAnnotatedInstance(t, key)
	}
	if err != nil {
		return t, err
	}
	return instance.(T), nil
}
