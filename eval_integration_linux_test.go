//go:build linux && webview_integration

package webview

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The unversioned libwebkit2gtk-4.1.so only exists where the WebKitGTK
// development files are installed. Runtime-only systems, including Flatpak,
// expose the library by its soname, so both the availability check and the
// engine's script evaluation have to find it under that name as well.
func TestGTKEvalRunsScript(t *testing.T) {
	if !IsAvailable() {
		t.Fatal("IsAvailable() did not find the WebKitGTK runtime library")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "<!doctype html><title>origin</title>")
	}))
	defer server.Close()
	done := make(chan error, 1)
	testMainTasks <- func() {
		w := NewHeadless(false)
		defer w.Destroy()
		// A binding is registered for documents that load later; the page reports
		// once it has loaded and again once Eval() ran a script inside it.
		var stages []string
		if err := w.Bind("report", func(stage string) {
			stages = append(stages, stage)
			switch stage {
			case "loaded":
				w.Eval("report('evaluated')")
			case "evaluated":
				w.Terminate()
			}
		}); err != nil {
			done <- err
			return
		}
		w.Init(`window.addEventListener("load", function() { report("loaded"); });`)
		timer := time.AfterFunc(10*time.Second, func() { w.Dispatch(w.Terminate) })
		defer timer.Stop()
		w.Navigate(server.URL + "/")
		w.Run()
		if len(stages) != 2 || stages[1] != "evaluated" {
			done <- fmt.Errorf("Eval() did not run its script, reported stages: %v", stages)
			return
		}
		done <- nil
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
