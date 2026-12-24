//go:build !windows

package tray

type Callbacks struct {
	OnShow   func()
	OnLock   func()
	OnQuit   func()
	OnUpdate func()
}

type Tray struct{}

func Start(tooltip string, cb Callbacks) *Tray {
	return &Tray{}
}

func (t *Tray) Stop()                        {}
func (t *Tray) Notify(title, message string) {}
