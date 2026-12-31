# ollama - reference

The full reference for the `ollama` package: the client, the shared `goloop/ai`
model, chat (interface and native), streaming, embeddings and models.

Ukrainian version: **[DOC.UK.md](DOC.UK.md)**.

## Contents

- [Mental model](#mental-model)
- [Creating a client](#creating-a-client)
- [Generate and Stream](#generate-and-stream)
- [Structured output](#structured-output)
- [Hosted web search](#hosted-web-search)
- [Capabilities and model-level refusals](#capabilities-and-model-level-refusals)
- [Native chat](#native-chat)
- [Tools and images](#tools-and-images)
- [Embeddings](#embeddings)
- [Models](#models)
- [Options and errors](#options-and-errors)

## Mental model

`ollama.Client` implements `ai.Client`, the provider-agnostic contract from
`github.com/goloop/ai`. The shared `Generate` and `Stream` cover the common
ground - chat with tools, images and streaming - so code written against the
interface runs on any provider, local or hosted.

Native power lives in `ChatCompletion`/`ChatStream` over `/api/chat`, embeddings
and the installed-model list. Ollama streams newline-delimited JSON, not
Server-Sent Events; the driver hides that.

```go
import (
	"github.com/goloop/ai"
	"github.com/goloop/ollama"
)
```

## Creating a client

```go
c := ollama.New("") // local server on http://localhost:11434

c = ollama.New(apiKey, ollama.WithBaseURL("https://ollama.example.com"))
```

The API key is optional; when set it is sent as a bearer token for
authenticated proxies in front of a server.

## Generate and Stream

```go
resp, err := c.Generate(ctx, &ai.Request{
	Model:    ollama.ModelLlama32,
	System:   "You are concise.",
	Messages: []ai.Message{ai.UserText("Name three primary colors.")},
})
resp.Text()
resp.ToolCalls()
resp.Usage
```

`Stream` returns `iter.Seq2[ai.Chunk, error]`: text deltas as chunks with
`Text`, a tool call as a chunk with `ToolCall`, and a final chunk with `Done`
and `Usage`.

```go
for chunk, err := range c.Stream(ctx, req) {
	if err != nil {
		return err
	}
	fmt.Print(chunk.Text)
}
```

If the stream ends before Ollama marks it done, `Stream` yields
`io.ErrUnexpectedEOF` rather than silently reporting a completed response.

## Structured output

`ai.Request.Format` maps onto the provider's own `format` field, so a request for JSON
is enforced by the provider rather than merely asked for:

```go
resp, err := c.Generate(ctx, &ai.Request{
	Model:    "the-model",
	Messages: []ai.Message{ai.UserText("Draft SEO fields for this article.")},
	Format: &ai.Format{
		Type:   ai.FormatJSONSchema,
		Name:   "seo",
		Schema: schema,
	},
})

var seo SEO
err = resp.JSON(&seo)
```

`ai.FormatJSON` sends the bare word `"json"` and `ai.FormatJSONSchema` sends
the schema directly - there is no wrapper object around it.


`ai.Response.Format` is `ai.FormatNative`: this provider enforces every shape
it accepts. Which models support schema mode is the provider's business - there
is no capability table here, so an unsupported pairing is reported by the
provider itself.

## Native chat

For provider-only options build a `ChatRequest` and call `ChatCompletion` or
`ChatStream`:

```go
resp, err := c.ChatCompletion(ctx, &ollama.ChatRequest{
	Model:    ollama.ModelLlama32,
	Messages: []ollama.Message{{Role: "user", Content: "as JSON"}},
	Format:   json.RawMessage(`"json"`),
	Options:  &ollama.Options{NumPredict: 256},
})
```

`Options` maps to Ollama's generation options (`temperature`, `top_p`,
`num_predict`, `stop`); `Format` sets structured output.

## Tools and images

Tool use and images use the shared `ai` types: `ai.Tool`, `ai.Image`,
`ai.ToolResult`. Ollama identifies a call by the name of its function rather than
by an ID, so a returned `ai.ToolUse` carries the function name as its `ID` (a
second call of the same function in one reply gets `name-2`), and
each tool result is sent with the name of the tool it answers (`tool_name`).
A call without arguments carries an empty object.
Inline image bytes are sent base64-encoded. The server does not fetch images, so
an image given only by URL is refused with `ErrImageURL`.

## Embeddings

```go
vecs, err := c.Embed(ctx, ollama.ModelLlama32, "hello", "world")
```

## Models

```go
models, err := c.Models(ctx) // installed models (the /api/tags endpoint)
models[0].Name               // "llama3.2:latest"
models[0].Details.ParameterSize
```

## Hosted web search

`ai.Request.Hosted` is answered with `ai.ErrNoHosted` before the request
leaves.

Models here run on the machine that serves them, and that server has no search
to run. There is no endpoint to route to and no sources to return.

The refusal is the documented behavior, not a gap left in silence: an answer
produced without the search that was asked for looks exactly like one produced
with it, so failing loudly is the only way you can tell them apart. If you would
rather have the answer anyway, ask again without `Hosted`.

## Capabilities and model-level refusals

This driver implements `ai.Capable` and reports no hosted capability - the
same answer `ai.Request.Hosted` already gets here, now available before the
call instead of only as an error after it. A conformance test pins the two
together.

A refusal the provider reports only as a 400 - "this model cannot produce that
format" - now arrives wrapped in `ai.ErrNoFormat`, so one `errors.Is` replaces
matching English prose in an error message; the provider's own `ai.APIError`
stays reachable with `errors.As`. The wrapping is deliberately narrow: only a
400, only a format the request actually asked for, only an error naming that
exact field.

## Options and errors

Options: `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`,
`WithHeader`.

A non-success response becomes an `*ai.APIError` with `Status`, `Message` and
the raw body:

```go
var apiErr *ai.APIError
if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
	// model not pulled yet
}
```

Requests missing a model or messages fail before the network with
`ai.ErrNoModel` or `ai.ErrNoMessages`.

## Release v1.1.4

Report malformed stream events and reject nil requests.

## Request behavior

For a cold local model, use a longer header deadline such as `ollama.WithTimeout(2*time.Minute)`. Use the request context to bound streaming after headers arrive.
