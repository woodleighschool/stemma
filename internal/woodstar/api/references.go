package api

import (
	"context"
	"fmt"
	"net/url"
)

// PackageReference resolves a relationship to the title, or with a version, to
// the title's package holding that version.
func (s *SoftwareDetail) PackageReference(version string) (Reference, error) {
	result := Reference{SoftwareID: s.ID}
	if version == "" {
		return result, nil
	}
	item, err := s.version(version)
	if err != nil {
		return result, err
	}
	if item == nil {
		return result, fmt.Errorf("unknown package %q", s.Name+"--"+version)
	}
	result.PackageID = item.ID
	return result, nil
}

// ExternalPins finds package IDs pinned by other software.
// The repository exposes references only on the referring package.
func (c *Client) ExternalPins(ctx context.Context) (map[int64]bool, error) {
	type links struct {
		Software  Identity    `json:"software"`
		Requires  []Reference `json:"requires"`
		UpdateFor []Reference `json:"update_for"`
	}
	items, err := list[links](ctx, c, "/api/munki/packages", url.Values{})
	if err != nil {
		return nil, fmt.Errorf("read package references: %w", err)
	}
	pins := map[int64]bool{}
	for _, item := range items {
		for _, refs := range [][]Reference{item.Requires, item.UpdateFor} {
			for _, ref := range refs {
				if ref.PackageID > 0 && ref.SoftwareID != item.Software.ID {
					pins[ref.PackageID] = true
				}
			}
		}
	}
	return pins, nil
}
