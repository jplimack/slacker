package slack

import (
	"context"
	"time"
)

// RecordSleeps replaces the retry sleep with one that records durations and returns at once.
func RecordSleeps(c *Client, got *[]time.Duration) {
	c.sleep = func(_ context.Context, d time.Duration) error { *got = append(*got, d); return nil }
}

// RecordWebhookSleeps does the same for a Webhook.
func RecordWebhookSleeps(w *Webhook, got *[]time.Duration) {
	w.sleep = func(_ context.Context, d time.Duration) error { *got = append(*got, d); return nil }
}
