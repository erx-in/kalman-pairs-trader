package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

type Mode int

const (
	K1D Mode = iota
	K2D
)

type Args struct {
	Base         string
	Hedge        string
	Start        time.Time
	End          time.Time
	Gran         marketdata.Granularity
	PrintPairs   bool
	Mode         Mode
	Q            float64
	R            float64
	InitAlpha    float64
	InitBeta     float64
	InitVar      float64
	EntryZ       float64
	ExitZ        float64
	StopZ        float64
	KellyFracCap float64
	MaxPosition  float64
}

type cliFlags struct {
	base         *string
	hedge        *string
	start        *string
	end          *string
	gran         *string
	printpairs   *bool
	mode         *string
	q            *float64
	r            *float64
	initAlpha    *float64
	initBeta     *float64
	initVar      *float64
	entryZ       *float64
	exitZ        *float64
	stopZ        *float64
	kellyFracCap *float64
	maxPosition  *float64
}

func defineFlags() *cliFlags {
	flags := &cliFlags{
		base:         flag.String("base", "", "Base product id, e.g. ETH-USD [required]"),
		hedge:        flag.String("hedge", "", "Hedge product id, e.g. BTC-USD [required]"),
		start:        flag.String("start", "", "Start time (unix seconds or RFC3339, e.g. 2024-04-01T00:00:00Z) [required]"),
		end:          flag.String("end", "", "End time (unix seconds or RFC3339, e.g. 2024-04-01T00:00:00Z) [required]"),
		gran:         flag.String("gran", "", "Granularity, e.g. ONE_MINUTE, ONE_HOUR, ONE_DAY [required]"),
		printpairs:   flag.Bool("printpairs", false, "Print close pair prices [default: false]"),
		mode:         flag.String("mode", "", "Kalman mode, e.g. K1D or K2D [required]"),
		q:            flag.Float64("q", 1e-5, "Process noise Q [default: 1e-5]"),
		r:            flag.Float64("r", 1e-3, "Measurement noise R [default: 1e-3]"),
		initAlpha:    flag.Float64("initalpha", 1, "Initial alpha [default: 1]"),
		initBeta:     flag.Float64("initbeta", 1, "Initial beta [default: 1]"),
		initVar:      flag.Float64("initvar", 1, "Initial variance [default: 1]"),
		entryZ:       flag.Float64("entryz", 2.0, "Entry Z-score [default: 2.0]"),
		exitZ:        flag.Float64("exitz", 0.5, "Exit Z-score [default: 0.5]"),
		stopZ:        flag.Float64("stopz", 4.0, "Stop Z-score [default: 4.0]"),
		kellyFracCap: flag.Float64("kellyfraccap", 0.2, "Kelly fraction cap [default: 0.2]"),
		maxPosition:  flag.Float64("maxposition", 1.0, "Maximum position [default: 1.0]"),
	}

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			"Usage:\n  %s -base ETH-USD -hedge BTC-USD -start 1711929600 -end 1711939600 -gran ONE_MINUTE -mode K1D\n\nFlags:\n",
			os.Args[0],
		)
		flag.PrintDefaults()
	}

	return flags
}

func validateRequiredFlags(flags *cliFlags) error {
	var missing []string
	if strings.TrimSpace(*flags.base) == "" {
		missing = append(missing, "-base")
	}
	if strings.TrimSpace(*flags.hedge) == "" {
		missing = append(missing, "-hedge")
	}
	if strings.TrimSpace(*flags.start) == "" {
		missing = append(missing, "-start")
	}
	if strings.TrimSpace(*flags.end) == "" {
		missing = append(missing, "-end")
	}
	if strings.TrimSpace(*flags.gran) == "" {
		missing = append(missing, "-gran")
	}
	if strings.TrimSpace(*flags.mode) == "" {
		missing = append(missing, "-mode")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required flags: %s", strings.Join(missing, ", "))
	}
	return nil
}

func parseTimeFlexible(s string) (time.Time, error) {
	if unix, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(unix, 0).UTC(), nil
	}

	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC(), nil
	}

	return time.Time{}, fmt.Errorf("invalid time format: %q (must be unix seconds or RFC3339)", s)
}

func parseTimeRange(start, end string) (startTime, endTime time.Time, err error) {
	startTime, err = parseTimeFlexible(start)

	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid start time: %w", err)
	}

	endTime, err = parseTimeFlexible(end)

	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid end time: %w", err)
	}

	if !endTime.After(startTime) {
		return time.Time{}, time.Time{}, errors.New("end time must be greater than start time")
	}

	return startTime, endTime, nil
}

func warnMisaligned(label string, t time.Time, gran string) {
	switch gran {
	case "ONE_MINUTE":
		if t.Second() != 0 || t.Nanosecond() != 0 {
			fmt.Printf("[WARN] %s time %s is not aligned to minute (has seconds or sub-seconds)\n", label, t.Format(time.RFC3339Nano))
		}
	case "ONE_HOUR":
		if t.Minute() != 0 || t.Second() != 0 || t.Nanosecond() != 0 {
			fmt.Printf("[WARN] %s time %s is not aligned to hour (has minutes, seconds, or sub-seconds)\n", label, t.Format(time.RFC3339Nano))
		}
	case "ONE_DAY":
		if t.Hour() != 0 || t.Minute() != 0 || t.Second() != 0 || t.Nanosecond() != 0 {
			fmt.Printf("[WARN] %s time %s is not aligned to day (has hour, minutes, seconds, or sub-seconds)\n", label, t.Format(time.RFC3339Nano))
		}
	}
}

func ParseArgs() (Args, error) {
	flags := defineFlags()
	flag.Parse()

	if err := validateRequiredFlags(flags); err != nil {
		return Args{}, fmt.Errorf("%w\n\n%s", err, usageString())
	}

	startTime, endTime, err := parseTimeRange(*flags.start, *flags.end)
	if err != nil {
		return Args{}, fmt.Errorf("invalid -start/-end: %w\n\n%s", err, usageString())
	}

	gran := strings.ToUpper(strings.TrimSpace(*flags.gran))

	warnMisaligned("Start", startTime, gran)
	warnMisaligned("End", endTime, gran)

	parsedMode, err := ParseMode(*flags.mode)
	if err != nil {
		return Args{}, fmt.Errorf("invalid -mode: must be K1D or K2D\n\n%s", usageString())
	}

	parsedGran, err := marketdata.ParseGranularity(gran)
	if err != nil {
		return Args{}, fmt.Errorf("invalid -gran: must be ONE_MINUTE, ONE_HOUR, ONE_DAY, etc\n\n%s", usageString())
	}

	return Args{
		Base:         strings.TrimSpace(*flags.base),
		Hedge:        strings.TrimSpace(*flags.hedge),
		Start:        startTime,
		End:          endTime,
		Gran:         parsedGran,
		PrintPairs:   *flags.printpairs,
		Mode:         parsedMode,
		Q:            *flags.q,
		R:            *flags.r,
		InitAlpha:    *flags.initAlpha,
		InitBeta:     *flags.initBeta,
		InitVar:      *flags.initVar,
		EntryZ:       *flags.entryZ,
		ExitZ:        *flags.exitZ,
		StopZ:        *flags.stopZ,
		KellyFracCap: *flags.kellyFracCap,
		MaxPosition:  *flags.maxPosition,
	}, nil
}

func usageString() string {
	var b strings.Builder
	fmt.Fprintf(&b,
		"Usage:\n  %s -base ETH-USD -hedge BTC-USD -start 1711929600 -end 1711939600 -gran ONE_MINUTE -mode K1D\n\nFlags:\n",
		os.Args[0],
	)
	flag.CommandLine.SetOutput(&b)
	flag.PrintDefaults()
	flag.CommandLine.SetOutput(os.Stderr)
	return b.String()
}

func ParseMode(s string) (Mode, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "K1D", "1D":
		return K1D, nil
	case "K2D", "2D":
		return K2D, nil
	default:
		return 0, errors.New("invalid mode: " + s)
	}
}
