package ollama

import (
	"encoding/json"
	"errors"

	"github.com/goloop/ai"
)

// ErrImageURL is returned for a request with an image given only by URL. The
// server does not fetch images: read the bytes and send them in Image.Data.
var ErrImageURL = errors.New("ollama: image has no data, and the server does not fetch URLs")

// parseError turns a non-success response body into an *ai.APIError. Ollama
// reports errors as {"error":"message"}.
func parseError(status int, body []byte) error {
	var w struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &w)

	return &ai.APIError{
		Status:  status,
		Message: w.Error,
		Raw:     append(json.RawMessage(nil), body...),
	}
}
