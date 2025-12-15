package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

func HumanMove(page *rod.Page, x, y float64) {
	startX, startY := 0.0, 0.0 

	ctrl1X := startX + (rand.Float64() * (x - startX) * 0.5) + (rand.Float64()*100 - 50)
	ctrl1Y := startY + (rand.Float64() * (y - startY) * 0.5) + (rand.Float64()*100 - 50)
	
	overshootX := x + (rand.Float64()*20 - 10)
	overshootY := y + (rand.Float64()*20 - 10)

	steps := 20 
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		
		cx := math.Pow(1-t, 3)*startX + 3*math.Pow(1-t, 2)*t*ctrl1X + 3*(1-t)*math.Pow(t, 2)*ctrl1X + math.Pow(t, 3)*overshootX
		cy := math.Pow(1-t, 3)*startY + 3*math.Pow(1-t, 2)*t*ctrl1Y + 3*(1-t)*math.Pow(t, 2)*ctrl1Y + math.Pow(t, 3)*overshootY


		_ = proto.InputDispatchMouseEvent{
			Type: proto.InputDispatchMouseEventTypeMouseMoved,
			X:    cx,
			Y:    cy,
		}.Call(page)
		
		time.Sleep(time.Duration(rand.Intn(10)+5) * time.Millisecond)
	}

	_ = proto.InputDispatchMouseEvent{
		Type: proto.InputDispatchMouseEventTypeMouseMoved,
		X:    x,
		Y:    y,
	}.Call(page)
}