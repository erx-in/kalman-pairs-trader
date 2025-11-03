package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/coinbase"
	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
	"github.com/erx-in/kalman-pairs-trader/internal/strategy"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fmt.Printf("\nKalman Filter Pairs Trading\n")
	fmt.Printf("========================\n")

	args, err := config.ParseArgs()
	must(err)

	fmt.Printf("Trading Pair:  %s/%s\n", args.Base, args.Hedge)
	fmt.Printf("Time Range:   %s to %s\n", args.Start.Format(time.RFC3339), args.End.Format(time.RFC3339))
	fmt.Printf("Granularity: %s\n\n", args.Gran)

	cfg, err := config.Load()
	must(err)

	fmt.Printf("Server: %s\n", cfg.Host)

	expSteps, err := marketdata.ExpectedSteps(args.Start, args.End, args.Gran)
	must(err)

	allPairs, err := coinbase.GetClosePairsChunked(cfg, args.Base, args.Hedge, args.Start, args.End, args.Gran, int(cfg.MaxSamples))
	must(err)

	fmt.Printf("Data Points: %d/%d (actual/expected)\n\n", len(allPairs), expSteps)
	closePairs := allPairs

	if args.PrintPairs {
		fmt.Printf("Price Data\n")
		fmt.Printf("==========\n")
		for _, c := range closePairs {
			fmt.Printf("%s  %s: %-10.2f  %s: %-10.2f\n",
				time.Unix(c.T, 0).UTC().Format(time.RFC3339),
				args.Base, c.Base,
				args.Hedge, c.Hedge)
		}
		fmt.Println()
	}

	res := strategy.SimulateKalmanTrading(args, closePairs)

	fmt.Printf("Backtest Results\n")
	fmt.Printf("=======================\n")
	fmt.Printf("PnL:           %8s\n", f(res.PnL))
	fmt.Printf("Sharpe Ratio:  %8s\n", f(res.Sharpe))
	fmt.Printf("Max Drawdown:  %8s\n", f(res.MaxDD))

	if args.Mode == config.K1D {
		fmt.Printf("β coefficient: %8s\n", f(res.LastBeta))
	} else {
		fmt.Printf("α coefficient: %8s\n", f(res.LastAlpha))
		fmt.Printf("β coefficient: %8s\n", f(res.LastBeta))
	}

	select {
	case <-time.After(250 * time.Millisecond):
		fmt.Printf("\nSimulation completed successfully\n")
	case <-ctx.Done():
		fmt.Printf("\nSimulation timed out\n")
	}
}

func f(x float64) string { return strconv.FormatFloat(x, 'f', 4, 64) }
