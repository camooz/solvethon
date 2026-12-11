package model

import (
	"fmt"
	"time"
)

func FormatDuration(d time.Duration) string {
	if d <= 60*time.Second {
		tenths := d.Round(100*time.Millisecond) / (100 * time.Millisecond)
		return fmt.Sprintf("%d.%ds", tenths/10, tenths%10)
	}
	seconds := d.Round(time.Second) / time.Second
	return fmt.Sprintf("%02dm%02ds", seconds/60, seconds%60)
}

func FormatMenuDuration(d time.Duration) string {
	if d < time.Hour {
		return FormatDuration(d)
	}
	tenths := d.Round(6*time.Minute) / (6 * time.Minute)
	return fmt.Sprintf("%d.%dh", tenths/10, tenths%10)
}
