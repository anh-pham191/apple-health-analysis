package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"health/internal/applehealth"
	"health/internal/healthanalyze"
)

func main() {
	envAge, _ := strconv.Atoi(os.Getenv("HEALTH_AGE"))
	envHeight, _ := strconv.ParseFloat(os.Getenv("HEALTH_HEIGHT_CM"), 64)
	envWeight, _ := strconv.ParseFloat(os.Getenv("HEALTH_WEIGHT_KG"), 64)

	input := flag.String("input", "apple_health_export/export.xml", "path to Apple Health export.xml")
	age := flag.Int("age", envAge, "age in years (required; defaults to $HEALTH_AGE)")
	sex := flag.String("sex", os.Getenv("HEALTH_SEX"), "biological sex: M or F (required; defaults to $HEALTH_SEX)")
	heightCM := flag.Float64("height-cm", envHeight, "height in cm (required; defaults to $HEALTH_HEIGHT_CM)")
	weightKG := flag.Float64("weight-kg", envWeight, "weight in kg (optional; defaults to $HEALTH_WEIGHT_KG, then latest BodyMass record)")
	format := flag.String("format", "md", "output format: md or json")
	nowFlag := flag.String("now", "", "override 'now' as YYYY-MM-DD for deterministic output (default: today)")
	flag.Parse()

	if *age <= 0 || *sex == "" || *heightCM <= 0 {
		fmt.Fprintln(os.Stderr, "error: -age, -sex, and -height-cm are required (set via flag or HEALTH_AGE / HEALTH_SEX / HEALTH_HEIGHT_CM env vars; see .env.example)")
		flag.Usage()
		os.Exit(2)
	}

	now := time.Now()
	if *nowFlag != "" {
		t, err := time.ParseInLocation("2006-01-02", *nowFlag, time.Local)
		if err != nil {
			log.Fatalf("parse -now: %v", err)
		}
		now = t
	}

	f, err := os.Open(*input)
	if err != nil {
		log.Fatalf("open %s: %v", *input, err)
	}
	defer f.Close()

	br := bufio.NewReaderSize(f, 1<<20)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sink := healthanalyze.NewAnalyzerSink()
	if err := applehealth.Parse(ctx, br, sink); err != nil {
		log.Fatalf("parse: %v", err)
	}

	demo := healthanalyze.Demographics{
		Age:      *age,
		Sex:      *sex,
		HeightCM: *heightCM,
		WeightKG: *weightKG,
	}
	if demo.WeightKG == 0 && len(sink.Weight) > 0 {
		// Latest BodyMass record as fallback.
		var latest healthanalyze.DateValue
		for _, v := range sink.Weight {
			if v.Date > latest.Date {
				latest = v
			}
		}
		demo.WeightKG = latest.Value
	}

	report := healthanalyze.Build(sink, demo, now)

	switch *format {
	case "md":
		fmt.Print(healthanalyze.Render(report))
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			log.Fatalf("encode: %v", err)
		}
	default:
		log.Fatalf("unknown -format %q (md or json)", *format)
	}
}
