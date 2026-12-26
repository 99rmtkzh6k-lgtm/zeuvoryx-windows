//go:build windows && amd64

package webview2

import (
	"runtime"
	"testing"

	"github.com/jchv/go-webview2/internal/w32"
	"github.com/jchv/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

type closeAtEmbed struct {
	browser
	sent bool
}

func (b *closeAtEmbed) Embed(hwnd uintptr) bool {
	b.sent = true
	// Send a genuine native WM_CLOSE on the owner STA, not a mock wndproc.
	windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageW").Call(hwnd, w32.WMClose, 0, 0)
	return b.browser.Embed(hwnd)
}

func TestLAB327WebViewHostVoluntaryClose(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	chromium := edge.NewChromium()
	b := &closeAtEmbed{browser:chromium}
	w := &webview{browser:b,bindings:map[string]interface{}{}}
	w.mainthread, _, _ = w32.Kernel32GetCurrentThreadID.Call()
	if w.CreateWithOptions(WindowOptions{Title:"ZEUVORYX LAB close at creation",Width:420,Height:320}) {
		t.Fatal("voluntarily closed host was reported as created")
	}
	if !b.sent || !w.creationCanceled || w.hwnd == 0 || getWindowContext(w.hwnd) != nil {
		t.Fatalf("voluntary close not recorded: sent=%t canceled=%t HWND=%v", b.sent,w.creationCanceled,w.hwnd)
	}
	r, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("IsWindow").Call(w.hwnd)
	if r != 0 {
		t.Fatal("closed native host still exists")
	}
	t.Log("LAB327_WEBVIEW_HOST_VOLUNTARY_CLOSE_PASS: native WM_CLOSE, no retained window")
}
