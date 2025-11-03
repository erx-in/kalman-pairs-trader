package marketdata

import (
	"fmt"
	"time"
)

type Granularity int

const (
	GranOneMinute Granularity = iota
	GranOneHour
	GranOneDay
)

func (g Granularity) String() string {
	switch g {
	case GranOneMinute:
		return "ONE_MINUTE"
	case GranOneHour:
		return "ONE_HOUR"
	case GranOneDay:
		return "ONE_DAY"
	default:
		return "INVALID_GRANULARITY"
	}
}

func ParseGranularity(s string) (Granularity, error) {
	switch s {
	case "ONE_MINUTE":
		return GranOneMinute, nil
	case "ONE_HOUR":
		return GranOneHour, nil
	case "ONE_DAY":
		return GranOneDay, nil
	default:
		return 0, fmt.Errorf("unknown granularity: %s", s)
	}
}

func GranularityToDuration(gran Granularity) (time.Duration, error) {
	switch gran {
	case GranOneMinute:
		return time.Minute, nil
	case GranOneHour:
		return time.Hour, nil
	case GranOneDay:
		return 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown granularity: %v", gran)
	}
}

func ExpectedSteps(start, end time.Time, gran Granularity) (int64, error) {
	var stepSec int64
	switch gran {
	case GranOneMinute:
		stepSec = 60
	case GranOneHour:
		stepSec = 3600
	case GranOneDay:
		stepSec = 86400
	default:
		return 0, fmt.Errorf("unknown granularity: %v", gran)
	}
	return int64(end.Sub(start).Seconds())/stepSec + 1, nil
}
