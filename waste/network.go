package waste

import "time"

// Network activity is deliberately unavailable in this deployment.
func Network(_ time.Duration, _ int) { panic("network testing disabled in hardened build") }
