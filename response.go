// Package rsvp is net/http middleware that handles content negotiation by inspecting
// data that you return to it through it's custom Handler interface.
//
// The middleware negotiates response format based on the Accept
// header, supporting JSON, XML, HTML, plain text, CSV, binary,
// and MessagePack (using -tags=rsvp_msgpack).
// This content negotiation extends to ALL responses, including redirects,
// allowing you to provide rich feedback in many contexts.
//
// The Accept header should be expected to be used as standardized; weighting is supported.
// If an acceptable fallback is not reached, a 406 Not Acceptable will be returned, and
// the Content-Type and body will be set as if Accept: */* had been sent.
//
// This makes rsvp particularly well-suited for APIs that serve multiple clients
// (browsers, mobile apps, CLI tools) and for taking advantage of principles such
// as REST and progressive enhancement.
package rsvp

import "time"

// Body represents the content body of an HTTP response.
//
// By default, it represents a 200 OK response. The Body.Status* methods (e.g. [Body.StatusFound]) may be used to set a non-200 status.
type Body struct {
	// Data is the raw data of the response payload to be rendered.
	//
	// IMPORTANT: A nil Data renders as JSON "null\n", not an empty response.
	// Use Data("") for a blank text/plain response body, or [Blank] for a blank response with no Content-Type.
	Data any
	// TemplateName sets the template that this Body may attempt to select from
	// [Config.HtmlTemplate] or [Config.TextTemplate],
	//
	// [ResponseWriter.DefaultTemplateName] may also be used to avoiding setting TemplateName multiple times on every return point of a single handler.
	//
	// It is not an error if a template is not found for one of the two templates; other formats will be attempted.
	TemplateName string
	// TODO: Perhaps a warning should be issued to stderr if this fails to match on both templates?

	// FlushOnByteCount sets the required number of bytes buffered before flushing to the client.
	//
	// Depending on your use case, [Body.WithStreamingThreshold] may be a more convient way to set this flag.
	FlushOnByteCount int

	// FlushOnInterval sets a duration that the writer will wait between flushes, provided there are bytes to flush.
	//
	// Depending on your use case, [Body.WithFlushOnInterval] may be a more convient way to set this flag.
	FlushOnInterval time.Duration

	// FlushOnWriteCount sets the number of Write() calls required before flushing
	// to the client. Useful for line/record-oriented formats (CSV rows, JSONL lines)
	// where each record is emitted via a single Write call, so flushing by record
	// count is more meaningful than flushing by byte count.
	//
	// Depending on your use case, [Body.WithFlushOnWriteCount] may be a more convenient way to set this flag.
	FlushOnWriteCount int

	statusCode int

	predeterminedMediaType string

	blankBodyOverride bool

	redirectLocation string
}

func (res *Body) isBlank() bool {
	return res.Data == nil && res.blankBodyOverride
}

// Blank will render as a blank response with no Content-Type.
//
// Status 200 by default.
func Blank() Body {
	return Body{blankBodyOverride: true}
}

// Data is a convenience function equivalent to instantiating Body{Data: data}
//
// IMPORTANT: nil Data renders as JSON "null\n", not an empty response.
// Use Data("") for a blank text/plain response body, or [Blank] for a blank response with no Content-Type.
func Data(data any) Body {
	return Body{Data: data}
}
