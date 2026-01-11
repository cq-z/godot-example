package ui

import (
	"math"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Node"
	"graphics.gd/variant/Callable"
	"graphics.gd/variant/Color"
	"graphics.gd/variant/Float"
	"graphics.gd/variant/Object"
	"graphics.gd/variant/Vector2"
)

func init() {
	classdb.Register[VoidLoad]()
	classdb.Register[VoidLoadSprite]()
}

type VoidLoad struct {
	Control.Extension[VoidLoad]
	Sprite *VoidLoadSprite
}

func (m *VoidLoad) Notification(what Object.Notification) {
	switch what {
	case Node.NotificationPostEnterTree:
		if m.AsNode().GetChildCount() == 0 {
			Callable.Defer(Callable.New(func() {
				//内容居中
				m.AsControl().SetAnchorsPreset(Control.LayoutPreset(Control.PresetFullRect))
			}))
		}
	}
}

type VoidLoadSprite struct {
	Control.Extension[VoidLoadSprite]

	// Control struct {
	// 	Control.Instance `gd:"Control"`
	// }
	customMinimumSize Vector2.XY

	dotCount    int
	pulseSpeed  float32
	radius      float32
	dotSize     float32
	color       Color.RGBA
	time        float32
	rotateSpeed float32
}

func (m *VoidLoadSprite) Ready() {
	m.customMinimumSize = Vector2.New(64, 64)
	m.dotCount = 12
	m.pulseSpeed = 4
	m.radius = 30
	m.dotSize = 3.5
	m.color = Color.X11.White
	m.AsNode().SetProcess(true)
}
func (m *VoidLoadSprite) Process(delta Float.X) {
	m.time += delta * m.pulseSpeed
	m.AsCanvasItem().QueueRedraw()
}
func (m *VoidLoadSprite) Draw() {
	center := Vector2.XY{
		X: m.AsControl().Size().X * 0.5,
		Y: m.AsControl().Size().Y * 0.5,
	}
	const TAU = float32(math.Pi * 2)

	for i := 0; i < m.dotCount; i++ {
		ratio := float32(i) / float32(m.dotCount)
		angle := m.rotateSpeed + TAU*ratio
		// 脉冲：0.3 ~ 1.0
		pulse := 0.7 + 0.7*math.Sin(float64(m.time*m.pulseSpeed-ratio*TAU))
		current := Vector2.New(math.Cos(float64(angle)), math.Sin(float64(angle)))
		pos := Vector2.XY{
			X: (current.X + center.X) * m.radius,
			Y: (current.Y + center.Y) * m.radius,
		}

		m.AsControl().AsCanvasItem().DrawCircle(pos, m.dotSize, Color.RGBA{1, 1, 1, Float.X(pulse)})
	}

}
