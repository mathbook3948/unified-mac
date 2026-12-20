package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
)

var actions = struct {
	sync.Mutex
	fns  map[int]func()
	next int
}{fns: map[int]func(){}, next: 1}

var actionTarget = sync.OnceValue(func() id {
	cls, err := objc.RegisterClass("UMActionTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("fire:"),
		Fn: func(_ id, _ objc.SEL, sender id) {
			tag := objc.Send[int](sender, sel("tag"))
			actions.Lock()
			fn := actions.fns[tag]
			actions.Unlock()
			if fn != nil {
				fn()
			}
		},
	}})
	if err != nil {
		panic("macos: register action target: " + err.Error())
	}
	return id(cls).Send(sel("new"))
})

func bindAction(control id, fn func()) int {
	actions.Lock()
	tag := actions.next
	actions.next++
	actions.fns[tag] = fn
	actions.Unlock()
	control.Send(sel("setTag:"), tag)
	control.Send(sel("setTarget:"), actionTarget())
	control.Send(sel("setAction:"), sel("fire:"))
	return tag
}

func unbindAction(tag int) {
	actions.Lock()
	delete(actions.fns, tag)
	actions.Unlock()
}
