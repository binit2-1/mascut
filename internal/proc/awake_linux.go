package proc

import (
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// StayAwake keeps the computer from falling asleep by itself until release is
// called. The screen may still go dark, and closing the lid or choosing sleep
// still works. Where a desktop cannot do it, nothing happens.
func StayAwake(why string) (release func()) {
	done, let := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(let)
		select { // short work needs no promise
		case <-done:
			return
		case <-time.After(5 * time.Second):
		}
		conn, err := dbus.ConnectSessionBus()
		if err != nil {
			return
		}
		// The desktop lets go of it when this connection ends, so also when
		// Mascut is stopped in the middle.
		defer conn.Close()
		const suspend = uint32(4)
		if err := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
			Call("org.freedesktop.portal.Inhibit.Inhibit", 0, "", suspend, map[string]dbus.Variant{"reason": dbus.MakeVariant(why)}).Err; err != nil {
			return
		}
		// KDE forgets to let go when it is asked at once after the wish.
		settled := time.After(time.Second)
		<-done
		<-settled
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(done) })
		select {
		case <-let:
		case <-time.After(2 * time.Second):
		}
	}
}
