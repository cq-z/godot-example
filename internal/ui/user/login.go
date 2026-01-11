package user

import (
	"github.com/cq-z/void/godot-dome/game/internal/infra/di"
	"github.com/cq-z/void/godot-dome/game/internal/infra/grpc"
	"github.com/cq-z/void/godot-dome/game/internal/ui"
	"graphics.gd/classdb"
	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/CenterContainer"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Engine"
	"graphics.gd/classdb/HBoxContainer"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
	"graphics.gd/classdb/Node"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/VBoxContainer"
	"graphics.gd/variant/Callable"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Signal"
)

func init() {
	classdb.Register[VoidLogin]()
}

type VoidLogin struct {
	Node.Extension[VoidLogin]
	DI           *di.DI
	classdb.Tool // so that methods will run in the editor
	Timer        Signal.Void

	Container struct {
		CenterContainer.Instance `gd:"CenterContainer"`
		Start                    struct {
			VBoxContainer.Instance `gd:"VBoxContainer"`
			Start                  Button.Instance `gd:"Start" `
			Exit                   Button.Instance `gd:"Exit" `
		}
		LoginForm struct {
			VBoxContainer.Instance `gd:"VBoxContainer"`
			Username               struct {
				HBoxContainer.Instance `gd:"HBoxContainer"`
				Label                  Label.Instance    `gd:"Label"` // will point to the "Label" child
				LineEdit               LineEdit.Instance `gd:"LineEdit"`
			}
			Password struct {
				HBoxContainer.Instance `gd:"HBoxContainer"`
				Label                  Label.Instance    `gd:"Label"` // will point to the "Label" child
				LineEdit               LineEdit.Instance `gd:"LineEdit"`
			}
			Login Button.Instance `gd:"Login" `
		}
	}
}

func (m *VoidLogin) Notification(what Object.Notification) {
	switch what {
	case Node.NotificationPostEnterTree:
		if m.AsNode().GetChildCount() == 0 {
			Callable.Defer(Callable.New(func() {
				//内容居中
				m.Container.AsControl().SetAnchorsPreset(Control.LayoutPreset(Control.PresetCenter))
				//隐藏开始ui
				m.Container.Start.AsCanvasItem().Hide()
				m.Container.Start.Start.SetText("Start")
				m.Container.Start.Exit.SetText("Exit")
				//隐藏登录ui
				m.Container.LoginForm.AsCanvasItem().Hide()
				m.Container.LoginForm.Username.Label.SetText("username")
				m.Container.LoginForm.Password.Label.SetText("password")
				m.Container.LoginForm.Login.SetText("Login")

			}))
		}
	}
}
func (m *VoidLogin) Ready() {
	//退出按钮
	m.Container.Start.Exit.AsBaseButton().OnPressed(func() {
		if tree, ok := Object.As[SceneTree.Instance](Engine.GetMainLoop()); ok {
			tree.Quit()
		}
	})
	//登录按钮
	m.Container.LoginForm.Login.AsBaseButton().OnPressed(func() {
		m.Login()
	})
	//确认用户是否登录
	m.GetUser()
}

// check login
func (m *VoidLogin) GetUser() {
	userClient, err := di.GetInstanceForInjector(m.DI, new(grpc.UserClient))
	if err != nil {
		panic(err)
	}
	//获取加载ui
	voidLoad, err := di.GetInstanceForInjector(m.DI, new(ui.VoidLoad))
	if err != nil {
		panic(err)
	}

	//获取登录信息
	m.Container.Start.AsCanvasItem().Hide()
	m.Container.LoginForm.AsCanvasItem().Hide()
	m.Container.AsNode().AddChild(voidLoad.AsNode())
	go func() {
		_, err = userClient.GetUser()
		Callable.Defer(Callable.New(func() {
			if err != nil {
				m.Container.LoginForm.AsCanvasItem().Show()
			} else {
				m.Container.Start.AsCanvasItem().Show()
			}
			//执行完成关闭加载UI
			m.Container.AsNode().RemoveChild(voidLoad.AsNode())
		}))
		m.Timer.Emit() // safe to call from a goroutine
	}()
}

// login
func (m *VoidLogin) Login() {
	userClient, err := di.GetInstanceForInjector(m.DI, new(grpc.UserClient))
	if err != nil {
		panic(err)
	}
	//获取加载ui
	voidLoad, err := di.GetInstanceForInjector(m.DI, new(ui.VoidLoad))
	if err != nil {
		panic(err)
	}
	//退出按钮
	m.Container.Start.Exit.AsBaseButton().OnPressed(func() {
		if tree, ok := Object.As[SceneTree.Instance](Engine.GetMainLoop()); ok {
			tree.Quit()
		}
	})
	//获取登录信息
	m.Container.AsNode().AddChild(voidLoad.AsNode())
	go func() {
		_, err = userClient.Login("", "")
		Callable.Defer(Callable.New(func() {
			if err != nil {
				//m.Container.LoginForm.AsCanvasItem().Show()
			} else {
				//m.Container.Start.AsCanvasItem().Show()
			}
			//执行完成关闭加载UI
			m.Container.AsNode().RemoveChild(voidLoad.AsNode())
		}))
		m.Timer.Emit() // safe to call from a goroutine
	}()
}
