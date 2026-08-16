// Command buoy-qc is a CLI for buoy data QC and sea-state analysis.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"buoy-qc/internal/obs"
	"buoy-qc/internal/qc"
	"buoy-qc/internal/sea"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: %s -readings <path> [-buoy <code>]\n", os.Args[0])
}

func main() {
	fs := flag.NewFlagSet("buoy-qc", flag.ContinueOnError)
	readings := fs.String("readings", "", "path to readings CSV")
	buoyFilter := fs.String("buoy", "", "optional buoy code filter")
	if err := fs.Parse(os.Args[1:]); err != nil {
		usage()
		os.Exit(2)
	}
	if *readings == "" {
		usage()
		os.Exit(2)
	}
	if err := run(*readings, *buoyFilter); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(readings, buoyFilter string) error {
	rs, err := obs.ParseReadings(readings)
	if err != nil {
		return err
	}
	if buoyFilter != "" {
		filtered := make([]obs.Reading, 0, len(rs))
		for _, r := range rs {
			if r.Buoy == buoyFilter {
				filtered = append(filtered, r)
			}
		}
		rs = filtered
	}
	if len(rs) == 0 {
		return fmt.Errorf("no readings to process")
	}

	byBuoy := obs.ByBuoy(rs)
	codes := make([]string, 0, len(byBuoy))
	for c := range byBuoy {
		codes = append(codes, c)
	}
	sort.Strings(codes)

	for _, code := range codes {
		list := byBuoy[code]
		rangeCount := 0
		for _, r := range list {
			if qc.RangeCheck(r) == 1 {
				rangeCount++
			}
		}
		waveht := series(list, func(r obs.Reading) float64 { return r.WaveHt })
		waveper := series(list, func(r obs.Reading) float64 { return r.WavePer })

		spikeCount := countTrue(qc.SpikeDetect(waveht, 2.0))
		flatCount := countTrue(qc.FlatCheck(waveht, 0.05))
		gradCount := countTrue(qc.GradientCheck(waveht, 2.0))

		hs := sea.SignificantWaveHt(waveht)
		mwp := sea.MeanWavePeriod(waveper)

		fmt.Printf("Buoy %s: n=%d range=%d spike=%d flat=%d gradient=%d Hs=%.3f meanPeriod=%.3f\n",
			code, len(list), rangeCount, spikeCount, flatCount, gradCount, hs, mwp)
	}

	allWave := series(rs, func(r obs.Reading) float64 { return r.WaveHt })
	rose := sea.WindRose(rs)
	ext := sea.ExtremeReturn(allWave, 50.0)

	fmt.Println("WindRose (sectors 0..7, degrees):")
	for i, f := range rose {
		fmt.Printf("  sector %d [%d,%d): %.4f\n", i, i*45, (i+1)*45, f)
	}
	fmt.Printf("ExtremeReturn waveht (50y): %.3f\n", ext)
	return nil
}

// series extracts a float64 slice from readings using pick.
func series(rs []obs.Reading, pick func(obs.Reading) float64) []float64 {
	out := make([]float64, len(rs))
	for i, r := range rs {
		out[i] = pick(r)
	}
	return out
}

// countTrue counts the true values in b.
func countTrue(b []bool) int {
	n := 0
	for _, v := range b {
		if v {
			n++
		}
	}
	return n
}
