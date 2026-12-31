package ollama

import (
	"context"
	"fmt"
)

// Embed embeds one or more inputs with a model and returns their vectors in
// order, using the native /api/embed endpoint.
func (c *Client) Embed(
	ctx context.Context,
	model string,
	input ...string,
) ([][]float64, error) {
	body := struct {
		Model string   `json:"model"`
		Input []string `json:"input"`
	}{Model: model, Input: input}

	var out struct {
		Embeddings [][]float64 `json:"embeddings"`
	}
	if err := c.postJSON(ctx, "/api/embed", body, &out); err != nil {
		return nil, err
	}
	if len(out.Embeddings) != len(input) {
		return nil, fmt.Errorf("ollama: expected %d embeddings, got %d",
			len(input), len(out.Embeddings))
	}
	return out.Embeddings, nil
}
