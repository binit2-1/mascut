//go:build !linux

package capture

import (
	"context"
	"errors"
)

func portalShot(context.Context, string) error { return errors.New("only on Linux") }

func portalFilm(context.Context, float64, string, func(string)) error {
	return errors.New("only on Linux")
}
