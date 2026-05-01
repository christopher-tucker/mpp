package coordinator

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
)

type partialAvg struct {
	sum   float64
	count int64
}

// DefaultSegmentPaths are the three local shard files produced by gensegments.
var DefaultSegmentPaths = []string{
	"data/segment_01.csv",
	"data/segment_02.csv",
	"data/segment_03.csv",
}

// Run executes a scatter-gather over segment CSV paths: each segment scans in parallel,
// then partial aggregates are merged into one global result.
func Run(plan QueryPlan, paths []string) (float64, error) {
	if plan.Agg != AggAvg {
		err := fmt.Errorf("unsupported aggregation")
		return 0, err
	}

	partials := make([]partialAvg, len(paths))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	for i, path := range paths {
		wg.Add(1)
		go func(i int, path string) {
			defer wg.Done()
			p, err := scanSegment(path, plan)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", path, err))
				return
			}
			partials[i] = p
		}(i, path)
	}

	wg.Wait()

	if len(errs) > 0 {
		err := errors.Join(errs...)
		return 0, err
	}

	avg, err := mergeAVG(partials)
	if err != nil {
		return 0, err
	}
	return avg, nil
}

func scanSegment(path string, plan QueryPlan) (partialAvg, error) {
	var out partialAvg

	f, err := os.Open(path)
	if err != nil {
		return out, err
	}

	r := csv.NewReader(f)
	r.ReuseRecord = true

	header, readErr := r.Read()
	if readErr != nil {
		closeErr := f.Close()
		return out, errors.Join(fmt.Errorf("read header: %w", readErr), closeErr)
	}

	colIdx, idxErr := columnIndices(header)
	if idxErr != nil {
		closeErr := f.Close()
		return out, errors.Join(idxErr, closeErr)
	}

	for {
		rec, rowErr := r.Read()
		if rowErr == io.EOF {
			break
		}
		if rowErr != nil {
			closeErr := f.Close()
			return out, errors.Join(rowErr, closeErr)
		}

		if len(rec) <= colIdx.status || len(rec) <= colIdx.battery {
			rowErr := fmt.Errorf("short row in %s", path)
			closeErr := f.Close()
			return out, errors.Join(rowErr, closeErr)
		}

		if rec[colIdx.status] != plan.StatusEquals {
			continue
		}

		bat, parseErr := strconv.ParseFloat(rec[colIdx.battery], 64)
		if parseErr != nil {
			closeErr := f.Close()
			wrapped := fmt.Errorf("parse Battery: %w", parseErr)
			return out, errors.Join(wrapped, closeErr)
		}

		out.sum += bat
		out.count++
	}

	closeErr := f.Close()
	if closeErr != nil {
		return out, closeErr
	}

	return out, nil
}

type colIdx struct {
	status  int
	battery int
}

func columnIndices(header []string) (colIdx, error) {
	var out colIdx
	var seenStatus, seenBattery bool

	for i, name := range header {
		switch name {
		case "Status":
			out.status = i
			seenStatus = true
		case "Battery":
			out.battery = i
			seenBattery = true
		}
	}

	if !seenStatus || !seenBattery {
		err := fmt.Errorf("CSV header must include Status and Battery columns")
		return out, err
	}

	return out, nil
}

func mergeAVG(partials []partialAvg) (float64, error) {
	var sum float64
	var count int64

	for _, p := range partials {
		sum += p.sum
		count += p.count
	}

	if count == 0 {
		err := fmt.Errorf("no rows matched filter across all segments")
		return 0, err
	}

	return sum / float64(count), nil
}
