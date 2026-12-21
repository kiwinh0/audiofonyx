package acquisition

import (
	"context"
	"fmt"
	"strings"
)

// SearchRemote queries one of the configured discovery providers. It is a
// preview only: no wanted item or candidate is stored until the user enqueues
// one of the results.
func (m *Manager) SearchRemote(ctx context.Context, source, text string) ([]Candidate, error) {
	text = strings.TrimSpace(text)
	if text == "" || strings.TrimSpace(source) == "" {
		return nil, fmt.Errorf("%w: source and q are required", ErrInvalidInput)
	}
	for _, provider := range m.providers {
		if provider.Name() != source {
			continue
		}
		candidates, err := provider.Search(ctx, Query{Title: text})
		if err != nil {
			return nil, err
		}
		for i := range candidates {
			candidates[i].Provider = provider.Name()
		}
		return candidates, nil
	}
	return nil, fmt.Errorf("%w: unknown source %q", ErrInvalidInput, source)
}
