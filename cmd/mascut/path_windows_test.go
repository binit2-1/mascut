package main

import "testing"

func TestChangePath(t *testing.T) {
	const own = `C:\Users\a\Mascut`
	for _, c := range []struct {
		path, want string
		add        bool
	}{
		{"", own, true},
		{`%X%\bin;C:\b;`, `%X%\bin;C:\b;` + own, true},
		{`C:\b;c:\users\A\mascut\`, `C:\b;c:\users\A\mascut\`, true},
		{`C:\b;` + own + `;C:\c`, `C:\b;C:\c`, false},
		{`C:\b;;C:\c`, `C:\b;;C:\c`, false},
	} {
		if got := changePath(c.path, own, c.add); got != c.want {
			t.Errorf("%q add=%v: %q", c.path, c.add, got)
		}
	}
}
