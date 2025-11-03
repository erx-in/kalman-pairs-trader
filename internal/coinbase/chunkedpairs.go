package coinbase

import (
	"fmt"
	"time"

	"github.com/erx-in/kalman-pairs-trader/internal/config"
	"github.com/erx-in/kalman-pairs-trader/internal/marketdata"
)

type Chunk struct {
	Start, End time.Time
}

func BuildChunks(start, end time.Time, gran marketdata.Granularity, maxSamples int) ([]Chunk, error) {
	granDur, err := marketdata.GranularityToDuration(gran)
	if err != nil {
		return nil, err
	}
	var chunks []Chunk
	chunkStart := start
	for chunkStart.Before(end) {
		chunkEnd := chunkStart.Add(time.Duration(maxSamples) * granDur)
		if chunkEnd.After(end) {
			chunkEnd = end
		}
		chunks = append(chunks, Chunk{Start: chunkStart, End: chunkEnd})
		if !chunkEnd.Before(end) {
			break
		}
		chunkStart = chunkEnd
	}
	return chunks, nil
}

func GetClosePairsChunked(cfg config.Config, base, hedge string, start, end time.Time, gran marketdata.Granularity, maxSamples int) ([]marketdata.ClosePair, error) {
	chunks, err := BuildChunks(start, end, gran, maxSamples)
	if err != nil {
		return nil, err
	}
	var allPairs []marketdata.ClosePair
	for i, c := range chunks {
		fmt.Printf("  Chunk %d: %s to %s\n", i+1, c.Start.Format(time.RFC3339), c.End.Format(time.RFC3339))
		pairs, err := GetClosePairs(cfg, base, hedge, c.Start, c.End, gran)
		if err != nil {
			return nil, err
		}
		allPairs = append(allPairs, pairs...)
	}
	return allPairs, nil
}
