package config

import (
	"flag"
	"os"
	"testing"

	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		input   string
		want    Mode
		wantErr bool
	}{
		{"K1D", K1D, false},
		{"k1d", K1D, false},
		{"1D", K1D, false},
		{"K2D", K2D, false},
		{"2D", K2D, false},
		{"invalid", 0, true},
		{"", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseMode(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMode(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseMode(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseTimeRange(t *testing.T) {
	tests := []struct {
		start   string
		end     string
		wantS   int64
		wantE   int64
		wantErr bool
	}{
		{"100", "200", 100, 200, false},
		{"100", "100", 0, 0, true},
		{"200", "100", 0, 0, true},
		{"abc", "200", 0, 0, true},
		{"100", "xyz", 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.start+"-"+tt.end, func(t *testing.T) {
			s, e, err := parseTimeRange(tt.start, tt.end)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseTimeRange(%q, %q) error = %v, wantErr %v", tt.start, tt.end, err, tt.wantErr)
			}
			if !tt.wantErr {
				if s.Unix() != tt.wantS || e.Unix() != tt.wantE {
					t.Errorf("parseTimeRange(%q, %q) = (%v, %v), want (%v, %v)", tt.start, tt.end, s.Unix(), e.Unix(), tt.wantS, tt.wantE)
				}
			}
		})
	}
}

func TestValidateRequiredFlags(t *testing.T) {
	flags := &cliFlags{
		base:  ptrString("A"),
		hedge: ptrString("B"),
		start: ptrString("1"),
		end:   ptrString("2"),
		gran:  ptrString("ONE_MINUTE"),
		mode:  ptrString("K1D"),
	}
	if err := validateRequiredFlags(flags); err != nil {
		t.Errorf("validateRequiredFlags() unexpected error: %v", err)
	}

	flags.base = ptrString("")
	if err := validateRequiredFlags(flags); err == nil {
		t.Error("validateRequiredFlags() expected error for missing base")
	}
}

func ptrString(s string) *string {
	return &s
}

func TestParseArgs_Valid(t *testing.T) {
	origArgs := os.Args
	defer func() { os.Args = origArgs; flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError) }()

	os.Args = []string{"cmd",
		"-base", "ETH-USD",
		"-hedge", "BTC-USD",
		"-start", "100",
		"-end", "200",
		"-gran", "ONE_MINUTE",
		"-mode", "K1D",
	}

	args, err := ParseArgs()
	if err != nil {
		t.Fatalf("ParseArgs() unexpected error: %v", err)
	}
	if args.Base != "ETH-USD" || args.Hedge != "BTC-USD" || args.Start.Unix() != 100 || args.End.Unix() != 200 || args.Gran != marketdata.GranOneMinute || args.Mode != K1D {
		t.Errorf("ParseArgs() got %+v", args)
	}
}

func TestParseArgs_MissingRequired(t *testing.T) {
	origArgs := os.Args
	defer func() { os.Args = origArgs; flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError) }()

	os.Args = []string{"cmd", "-base", "ETH-USD"}
	_, err := ParseArgs()
	if err == nil {
		t.Error("ParseArgs() expected error for missing required flags")
	}
}
