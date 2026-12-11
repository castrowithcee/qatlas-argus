package runs

// Limits are the limits of CPU and memory of one run; zero is no limit.
type Limits struct{ CPUPercent, MemoryMB int }

func (l Limits) any() bool { return l.CPUPercent > 0 || l.MemoryMB > 0 }
