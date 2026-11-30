// Package blockkit provides typed builders, JSON encoding and validation for
// Slack Block Kit: composition objects, blocks, block elements and the modal
// and Home tab views that carry them.
//
// Field names, required fields and limits follow the pages under
// https://docs.slack.dev/reference/block-kit and
// https://docs.slack.dev/reference/views. Slack publishes no JSON Schema, so
// the limits are transcribed from those pages; [Validate] asks Slack itself
// through the blocks.validate method.
//
// Every block and element is an exported struct with exported fields, so a
// caller can build one with a literal or with the short New... constructors and
// chainable With... methods. Marshalling always emits the "type" member.
// Unmarshalling dispatches on "type"; a type this package does not know decodes
// into [UnknownBlock] or [UnknownElement] and marshals back unchanged.
package blockkit
