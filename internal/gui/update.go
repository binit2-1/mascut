package gui

import (
	"context"

	"github.com/wrenlyte/mascut/internal/update"
)

// NewVersion is the newer Mascut to tell about, or nil.
func (s *Service) NewVersion(ctx context.Context, current string) *update.Release {
	return update.Newer(ctx, current)
}

// SkipVersion hides the notice until the version after this one.
func (s *Service) SkipVersion(version string) error { return update.Skip(version) }

// UpdateNotice says whether Mascut looks for newer versions.
func (s *Service) UpdateNotice() bool { return !update.Load().Off }

// SetUpdateNotice switches that on or off.
func (s *Service) SetUpdateNotice(on bool) error { return update.Turn(on) }
