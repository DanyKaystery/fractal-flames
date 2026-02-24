package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"hw4-fractal-flame/internal/application"
	"hw4-fractal-flame/internal/infrastructure/config"
	"hw4-fractal-flame/internal/infrastructure/png"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}


func run(args []string) error {
	cfg, err := config.Load(args)
	if err != nil {
		return err
	}

	log.Printf("config: %dx%d iters=%d threads=%d output=%s seed=%d",
		cfg.Size.Width, cfg.Size.Height, cfg.IterationCount, cfg.Threads, cfg.OutputPath, cfg.Seed)

	start := time.Now()

	gen := application.NewGenerator()
	img, err := gen.Generate(cfg)
	if err != nil {
		return err
	}

	if err := png.Write(cfg.OutputPath, img); err != nil {
		return err
	}

	elapsed := time.Since(start)
	log.Printf("done: %s", elapsed)

	return nil
}

var _ = flag.ErrHelp
