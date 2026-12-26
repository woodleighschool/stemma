package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// ResolveLabels looks up labels by name. The search matches
// substrings, but label names are unique, so only an exact match identifies a
// label.
func (c *Client) ResolveLabels(ctx context.Context, names []string) (map[string]Label, error) {
	found := map[string]Label{}
	for _, name := range names {
		if _, known := found[name]; known {
			continue
		}
		items, err := list[Label](ctx, c, "/api/labels", url.Values{"q": {name}})
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			if item.Name == name && item.ID > 0 {
				found[name] = item
				break
			}
		}
		if _, ok := found[name]; !ok {
			return nil, fmt.Errorf("unknown label %q", name)
		}
	}
	return found, nil
}

// LabelName returns the name of the label with this id.
func (c *Client) LabelName(ctx context.Context, id int64) (string, error) {
	var label struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := c.request(ctx, http.MethodGet, "/api/labels/"+strconv.FormatInt(id, 10), nil, &label); err != nil {
		return "", err
	}
	if label.ID != id || label.Name == "" {
		return "", errors.New("label response does not match its id")
	}
	return label.Name, nil
}
