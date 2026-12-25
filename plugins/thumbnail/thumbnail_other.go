//go:build !darwin || ios

package thumbnail

import (
	"context"
	"errors"
	"image"
)

func generate(context.Context, Request) (*image.RGBA, error) { return nil, errors.ErrUnsupported }

func measure(string) (width, height float64, ok bool) { return 0, 0, false }
