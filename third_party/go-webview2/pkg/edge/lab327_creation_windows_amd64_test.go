//go:build windows && amd64

package edge

import (
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/jchv/go-webview2/internal/w32"
	"golang.org/x/sys/windows"
)

// The control cases exercise the actual completion handlers, including HRESULT
// zero-extension from Win32 to a 64-bit Go uintptr.
func TestLAB327WebViewCompletionGuards(t *testing.T) {
	for _, hr := range []uintptr{0, 0x80004004, 0x80004005, 0x80070057} {
		e := NewChromium()
		e.CreateCoreWebView2ControllerCompleted(hr, nil)
		if atomic.LoadUintptr(&e.inited) != initFailed || e.controller != nil || e.webview != nil {
			t.Fatalf("controller callback accepted missing controller for HRESULT 0x%08x", hr)
		}
		e = NewChromium()
		e.EnvironmentCompleted(hr, nil)
		if atomic.LoadUintptr(&e.inited) != initFailed || e.environment != nil {
			t.Fatalf("environment callback accepted missing environment for HRESULT 0x%08x", hr)
		}
	}
	if !failedHRESULT(0x80004004) || failedHRESULT(1) || failedHRESULT(0) {
		t.Fatal("HRESULT was not interpreted as signed 32-bit")
	}
	e := NewChromium()
	e.CancelInitialization()
	e.CreateCoreWebView2ControllerCompleted(0x80004004, nil)
	e.EnvironmentCompleted(0x80004005, nil)
	if atomic.LoadUintptr(&e.inited) != initFailed || e.Embed(1) {
		t.Fatal("late callback or Embed revived canceled creation")
	}
}

type realAbortEnvironment struct {
	*Chromium
	parent uintptr
	requested, destroyed bool
}

func (o *realAbortEnvironment) EnvironmentCompleted(hr uintptr, env *ICoreWebView2Environment) uintptr {
	result := o.Chromium.EnvironmentCompleted(hr, env)
	// The real native controller request returned while the completion is pending.
	if atomic.LoadUintptr(&o.inited) == initPending && o.environment != nil {
		o.requested = true
		r, _, _ := w32.User32DestroyWindow.Call(o.parent)
		o.destroyed = r != 0
	}
	return result
}

type realAbortController struct {
	*Chromium
	seen, nilController bool
	hr uint32
}

func (o *realAbortController) CreateCoreWebView2ControllerCompleted(hr uintptr, controller *ICoreWebView2Controller) uintptr {
	o.seen = true
	o.nilController = controller == nil
	o.hr = uint32(hr)
	return o.Chromium.CreateCoreWebView2ControllerCompleted(hr, controller)
}

// Real runtime / fresh profile. DestroyWindow is called just after the actual
// CreateCoreWebView2Controller request returns, before its async completion.
// This reproduces the precise crash path from the installed LAB executable.
func TestLAB327WebViewRealControllerAbort(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := w32.Ole32CoInitializeEx.Call(0, 2)
	if failedHRESULT(hr) {
		t.Fatalf("STA initialization: HRESULT 0x%08x", uint32(hr))
	}
	defer windows.NewLazySystemDLL("ole32.dll").NewProc("CoUninitialize").Call()
	class, _ := windows.UTF16PtrFromString("STATIC")
	title, _ := windows.UTF16PtrFromString("ZEUVORYX LAB real controller abort")
	hwnd, _, err := w32.User32CreateWindowExW.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0xCF0000, 0, 0, 420, 320, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("fixture HWND: %v", err)
	}
	defer w32.User32DestroyWindow.Call(hwnd)
	profile, profileErr := os.MkdirTemp("", "lab327-webview-abort-")
	if profileErr != nil {
		t.Fatal(profileErr)
	}
	// WebView2 may retain handles briefly after abort; the temporary runner owns
	// this isolated profile, never a real user's data.
	defer func() {
		if err := os.RemoveAll(profile); err != nil {
			t.Logf("ephemeral profile cleanup deferred to runner: %v", err)
		}
	}()
	e := NewChromium()
	e.DataPath = profile
	defer func() {
		if e.environment != nil {
			_, _, _ = e.environment.vtbl.Release.Call(uintptr(unsafe.Pointer(e.environment)))
			e.environment = nil
		}
	}()
	environment := &realAbortEnvironment{Chromium:e,parent:hwnd}
	controller := &realAbortController{Chromium:e}
	e.envCompleted = newICoreWebView2CreateCoreWebView2EnvironmentCompletedHandler(environment)
	e.controllerCompleted = newICoreWebView2CreateCoreWebView2ControllerCompletedHandler(controller)
	if e.Embed(hwnd) {
		t.Fatal("aborted real creation was reported as initialized")
	}
	if !environment.requested || !environment.destroyed || !controller.seen || !controller.nilController || controller.hr != 0x80004004 {
		t.Fatalf("real cancellation not observed: requested=%t destroyed=%t callback=%t nil=%t hr=0x%08x", environment.requested, environment.destroyed, controller.seen, controller.nilController, controller.hr)
	}
	if atomic.LoadUintptr(&e.inited) != initFailed || e.webview != nil || e.controller != nil {
		t.Fatal("failed creation retained a usable controller")
	}
	t.Log("LAB327_WEBVIEW_REAL_E_ABORT_PASS: actual controller request, parent destroyed, E_ABORT/nil callback, no panic")
}
