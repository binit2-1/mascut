package proc

import "testing"

// It must never hold anybody up, with a desktop or without one.
func TestStayAwake(t *testing.T) {
	StayAwake("a test")()
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nowhere")
	StayAwake("a test")()
}
