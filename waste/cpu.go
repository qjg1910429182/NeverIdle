package waste
import "time"
func CPU(_ time.Duration) { panic("periodic CPU workload disabled; use CPUPercent") }
