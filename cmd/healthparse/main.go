package main

import (
	"bufio"
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"health/internal/applehealth"
)

func main() {
	input := flag.String("input", "apple_health_export/export.xml", "path to Apple Health export.xml")
	flag.Parse()

	f, err := os.Open(*input)
	if err != nil {
		log.Fatalf("open %s: %v", *input, err)
	}
	defer f.Close()

	// 1 MiB buffer speeds up reads from hundreds-of-MB export.xml on darwin.
	br := bufio.NewReaderSize(f, 1<<20)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sink := applehealth.NewJSONLSink(os.Stdout)
	if err := applehealth.Parse(ctx, br, sink); err != nil {
		log.Fatalf("parse: %v", err)
	}
}
