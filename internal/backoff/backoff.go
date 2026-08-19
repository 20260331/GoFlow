package backoff

import "time"

type Strategy string

const (
	Fixed       Strategy = "fixed"
	Linear      Strategy = "linear"
	Exponential Strategy = "exponential"
)

func Delay(strategy Strategy, initial, maximum time.Duration, attempt int) time.Duration {
	if initial <= 0 || attempt <= 0 {
		return 0
	}
	var multiplier time.Duration
	switch strategy {
	case Linear:
		multiplier = time.Duration(attempt)
	case Exponential:
		multiplier = 1 << min(attempt-1, 30)
	default:
		multiplier = 1
	}
	result := initial * multiplier
	if maximum > 0 && result > maximum {
		return maximum
	}
	return result
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}
