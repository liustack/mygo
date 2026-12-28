//go:build darwin && !ios

package darwin

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

// In a process of its own, as TestKeepIn: WebKit requires the main thread.
func init() {
	if os.Getenv("MYGO_TEST_AUTOPLAY") != "1" {
		return
	}
	runtime.LockOSThread()
	openWebKit()
	withPool(func() {
		asks := func(from uintptr, allow, silent, opened bool) int {
			cfg := alloc("WKWebViewConfiguration")
			defer release(cfg)
			send(cfg, "setMediaTypesRequiringUserActionForPlayback:", from)
			setAutoplay(cfg, allow, silent, opened)
			return sendInt(cfg, "mediaTypesRequiringUserActionForPlayback")
		}
		for _, c := range []struct {
			what                  string
			from                  uintptr
			allow, silent, opened bool
			want                  int
		}{
			{"silent", 0, false, true, false, 1}, {"silent, opened by one that may play", 0, false, true, true, 1},
			{"allowed, opened by a silent one", 1, true, false, true, 0}, {"its own policy, opened by a silent one", 1, false, false, true, 0},
		} {
			if got := asks(c.from, c.allow, c.silent, c.opened); got != c.want {
				fmt.Fprintf(os.Stderr, "%s: media types that wait for the user %d, want %d\n", c.what, got, c.want)
				os.Exit(1)
			}
		}
	})
	os.Exit(0)
}

// A silent page's sound waits for the user, that of others does not on macOS.
func TestAutoplayPolicy(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "MYGO_TEST_AUTOPLAY=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}
