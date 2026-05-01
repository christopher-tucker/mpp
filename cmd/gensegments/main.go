package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"time"
)

const (
	rowsPerSegment = 1_000_000
	numRobots      = 300 // fleet size; many log rows share the same robot_id
)

// Timestamps are sampled uniformly in [tsMin, tsMax) — April 23–30, 2026 inclusive.
var (
	tsMin = time.Date(2026, 4, 23, 0, 0, 0, 0, time.UTC)
	tsMax = time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC) // exclusive upper bound
)

// Status values match future WHERE clauses (no commas → safe unquoted CSV).
var statuses = []string{"Active", "Idle", "Charging", "Error"}

func main() {
	err := run(os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gensegments: %v\n", err)
		os.Exit(1)
	}
}

func run(log io.Writer) error {
	rng := rand.New(rand.NewPCG(42, 42))

	for seg := range 3 {
		path := fmt.Sprintf("data/segment_%02d.csv", seg+1)
		n, err := writeSegment(path, seg, rng)
		if err != nil {
			return err
		}
		fmt.Fprintf(log, "wrote %d rows → %s\n", n, path)
	}
	return nil
}

func writeSegment(path string, segIndex int, rng *rand.Rand) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}

	w := bufio.NewWriterSize(f, 1<<20)
	_, err = io.WriteString(w, "ID,robot_id,Status,Battery,Timestamp\n")
	if err != nil {
		return 0, err
	}

	idOffset := segIndex * rowsPerSegment
	span := int64(tsMax.Sub(tsMin))

	buf := make([]byte, 0, 160)

	for i := range rowsPerSegment {
		id := idOffset + i + 1
		robotID := rng.IntN(numRobots) + 1
		st := statuses[rng.IntN(len(statuses))]
		battery := rng.Float64() * 100
		ts := tsMin.Add(time.Duration(rng.Int64N(span)))

		buf = buf[:0]
		buf = strconv.AppendInt(buf, int64(id), 10)
		buf = append(buf, ',')
		buf = strconv.AppendInt(buf, int64(robotID), 10)
		buf = append(buf, ',')
		buf = append(buf, st...)
		buf = append(buf, ',')
		buf = strconvAppendFloat(buf, battery)
		buf = append(buf, ',')
		buf = ts.AppendFormat(buf, time.RFC3339)

		buf = append(buf, '\n')
		_, err = w.Write(buf)
		if err != nil {
			return i, err
		}
	}

	err = w.Flush()
	if err != nil {
		return rowsPerSegment, err
	}
	err = f.Close()
	if err != nil {
		return rowsPerSegment, err
	}
	return rowsPerSegment, nil
}

func strconvAppendFloat(b []byte, f float64) []byte {
	// Two decimals; consistent width-ish for aggregates demo.
	v := int(f*100 + 0.5)
	if v < 0 {
		v = 0
	}
	if v > 10000 {
		v = 10000
	}
	whole := v / 100
	frac := v % 100
	b = strconv.AppendInt(b, int64(whole), 10)
	b = append(b, '.')
	if frac < 10 {
		b = append(b, '0')
	}
	b = strconv.AppendInt(b, int64(frac), 10)
	return b
}
