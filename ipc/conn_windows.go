//go:build windows

package ipc

import (
	"net"
	"os/user"
	"regexp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"github.com/Microsoft/go-winio"
	"github.com/tailscale/win"
)

func init() {
	if user, err := user.Current(); err == nil {
		PipeName += regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(user.Name, "")
	}
}

func Dial() (net.Conn, error) {
	return winio.DialPipe(PipeName, nil)
}

func Listen() (net.Listener, error) {
	return winio.ListenPipe(PipeName, nil)
}

func DestroyConn() error {
	// Windows named pipes automatically clean up
	return nil
}

func ShowWindow(w fyne.Window) {
	w.Show()

	if native, ok := w.(driver.NativeWindow); ok {
		native.RunNative(func(ctx any) {
			if c, ok := ctx.(driver.WindowsWindowContext); ok {
				hwnd := win.HWND(c.HWND)
				if win.IsIconic(hwnd) {
					win.ShowWindow(hwnd, win.SW_RESTORE)
				}
			}
		})
	}

	w.RequestFocus()
}
