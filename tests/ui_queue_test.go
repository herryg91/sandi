package tests

import (
	"sync"

	"fyne.io/fyne/v2"
)

// queuedTestApp lets the test goroutine apply asynchronous UI changes in order.
type queuedTestApp struct {
	fyne.App
	driver *queuedTestDriver
}

func (a *queuedTestApp) Driver() fyne.Driver { return a.driver }

type queuedTestDriver struct {
	fyne.Driver
	mu      sync.Mutex
	pending []func()
	phone   bool
}

// Device is the one of the test driver, or a phone.
func (d *queuedTestDriver) Device() fyne.Device {
	if d.phone {
		return phoneDevice{d.Driver.Device()}
	}
	return d.Driver.Device()
}

type phoneDevice struct{ fyne.Device }

func (phoneDevice) IsMobile() bool { return true }

func (d *queuedTestDriver) DoFromGoroutine(fn func(), wait bool) {
	if wait {
		done := make(chan struct{})
		work := fn
		fn = func() {
			work()
			close(done)
		}
		d.mu.Lock()
		d.pending = append(d.pending, fn)
		d.mu.Unlock()
		<-done
		return
	}
	d.mu.Lock()
	d.pending = append(d.pending, fn)
	d.mu.Unlock()
}

func (d *queuedTestDriver) drain() {
	d.mu.Lock()
	work := d.pending
	d.pending = nil
	d.mu.Unlock()
	for _, fn := range work {
		fn()
	}
}

// NewWindow gives a window whose close button a test can press.
func (a *queuedTestApp) NewWindow(title string) fyne.Window {
	return &closableWindow{Window: a.App.NewWindow(title)}
}

type closableWindow struct {
	fyne.Window
	intercept func()
}

func (w *closableWindow) SetCloseIntercept(f func()) { w.intercept = f }
