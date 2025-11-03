package marketdata

import (
	"reflect"
	"testing"
)

type testCandle struct {
	Start int64
	Close float64
}

func TestGetClosePairs(t *testing.T) {
	base := []Candle{
		{Start: 1, Close: 10},
		{Start: 2, Close: 20},
		{Start: 3, Close: 30},
	}
	hedge := []Candle{
		{Start: 2, Close: 200},
		{Start: 3, Close: 300},
		{Start: 4, Close: 400},
	}

	want := []ClosePair{
		{T: 2, Base: 20, Hedge: 200},
		{T: 3, Base: 30, Hedge: 300},
	}

	got := GetClosePairs(base, hedge)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GetClosePairs() = %v, want %v", got, want)
	}
}

func TestGetClosePairs_EmptyInput(t *testing.T) {
	if pairs := GetClosePairs(nil, nil); len(pairs) != 0 {
		t.Errorf("GetClosePairs(nil, nil) = %v, want []", pairs)
	}
	if pairs := GetClosePairs([]Candle{}, []Candle{}); len(pairs) != 0 {
		t.Errorf("GetClosePairs(empty, empty) = %v, want []", pairs)
	}
}

func TestGetClosePairs_NoMatches(t *testing.T) {
	base := []Candle{{Start: 1, Close: 10}}
	hedge := []Candle{{Start: 2, Close: 20}}
	if pairs := GetClosePairs(base, hedge); len(pairs) != 0 {
		t.Errorf("GetClosePairs(no matches) = %v, want []", pairs)
	}
}
