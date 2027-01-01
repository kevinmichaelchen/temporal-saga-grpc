package simulated

import (
	"log/slog"
	"time"
)

// Sleep - Sleeps for a random duration.
func Sleep() {
	minMillis := 100
	maxMillis := 300

	roll, err := generateRandomNumber(maxMillis - minMillis + 1)
	if err != nil {
		sleepDuration := time.Millisecond * time.Duration(minMillis)
		slog.Info("Sleeping...", "sleep", sleepDuration, "err", err)
		time.Sleep(sleepDuration)

		return
	}

	sleepDuration := time.Millisecond * time.Duration(roll+minMillis)
	slog.Info("Sleeping...", "sleep", sleepDuration)
	time.Sleep(sleepDuration)
}
