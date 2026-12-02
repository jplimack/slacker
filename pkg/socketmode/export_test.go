package socketmode

import "time"

// SetIdleTimeout shrinks the dead-connection timeout for tests.
func SetIdleTimeout(c *Client, d time.Duration) { c.idleTimeout = d }
