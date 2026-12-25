package thumbnail

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestMakeChecksWhatIsAskedFor(t *testing.T) {
	for name, r := range map[string]Request{
		"no size":        {Path: "a.png"},
		"no height":      {Path: "a.png", Width: 10},
		"negative":       {Path: "a.png", Width: -1, Height: 10},
		"negative scale": {Path: "a.png", Width: 10, Height: 10, Scale: -1},
		"huge":           {Path: "a.png", Width: 3000, Height: 10, Scale: 2},
	} {
		if _, err := Make(t.Context(), r); err == nil || errors.Is(err, os.ErrNotExist) || errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("%s: %v", name, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Make(ctx, Request{Path: "a.png", Width: 10, Height: 10}); !errors.Is(err, context.Canceled) {
		t.Errorf("an ended context: %v", err)
	}
}
