//go:build darwin && !ios

package darwin

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

// In a process of its own, as TestWebsiteDataStoreProxy: WebKit requires
// the main thread.
func init() {
	if os.Getenv("MYGO_TEST_KEEP_IN") != "1" {
		return
	}
	runtime.LockOSThread()
	openWebKit()
	fail := func(what string) {
		fmt.Fprintln(os.Stderr, what)
		os.Exit(1)
	}
	withPool(func() {
		cfg := alloc("WKWebViewConfiguration")
		prefs := retain(send(cfg, "preferences")) // as the page that opened it does
		link, get, _ := findWebKitFeature(prefs, spiLinkPreconnect)
		if link == 0 || !respondsTo(prefs, spiPeerConnectionEnabled) {
			os.Exit(77)
		}
		on := func(p id) (peer, preconnect bool) {
			return sendBool(p, spiPeerConnectionEnabled), sendBool(p, get, uintptr(link))
		}
		if a, b := on(prefs); !a || !b {
			fail("they are off without being turned off")
		}
		own, shared := keepIn(cfg, prefs, true)
		if a, b := on(own); own == prefs || shared || a || b {
			fail("a page opened by another has WebRTC or connects to the hosts of links")
		}
		if a, b := on(prefs); !a || !b {
			fail("the page that opened it lost them")
		}
		if same, _ := keepIn(cfg, own, false); same != own {
			fail("preferences of its own were copied")
		}
	})
	os.Exit(0)
}

// The preferences of an untrusted page have no WebRTC and connect to no
// host of a link, and those of the page that opened it stay as they were.
func TestKeepIn(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "MYGO_TEST_KEEP_IN=1")
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 77 {
		t.Skip("this WebKit does not say")
	}
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
