package retention

import "fmt"

// FormatBytes writes a number of bytes for people, such as 12 B, 1.5 KB or 3.0 MB, with units of 1024 bytes.
func FormatBytes(n int64) string {
	f, unit := float64(n), "B"
	for _, u := range []string{"KB", "MB", "GB", "TB"} {
		if f < 1024 {
			break
		}
		f, unit = f/1024, u
	}
	if unit == "B" {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, unit)
}
