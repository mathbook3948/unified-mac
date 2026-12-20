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

var actionTarget = sync.OnceValue(func() ID {
	class, err := objc.RegisterClass("UMActionTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: Sel("fire:"),
		Fn: func(_ ID, _ objc.SEL, sender ID) {
			tag := objc.Send[int](sender, Sel("tag"))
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
	return ID(class).Send(Sel("new"))
})

func bindAction(control ID, fn func()) int {
	loadFrameworks()
	actions.Lock()
	tag := actions.next
	actions.next++
	actions.fns[tag] = fn
	actions.Unlock()
	control.Send(Sel("setTag:"), tag)
	control.Send(Sel("setTarget:"), actionTarget())
	control.Send(Sel("setAction:"), Sel("fire:"))
	return tag
}

func unbindAction(tag int) {
	actions.Lock()
	delete(actions.fns, tag)
	actions.Unlock()
}
