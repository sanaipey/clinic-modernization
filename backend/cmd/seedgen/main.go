// Command seedgen writes the deterministic synthetic seed SQL file.
//
//	cd backend && go run ./cmd/seedgen                      # default seed, 1000 patients
//	go run ./cmd/seedgen -out - | head                       # print to stdout
//
// The committed file database/seeds/002_synthetic_seed.sql must equal the
// output of the default configuration; internal/seed tests enforce this.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"clinic-modernization/backend/internal/seed"
)

func main() {
	cfg := seed.DefaultConfig()
	out := flag.String("out", filepath.Join("..", "database", "seeds", "002_synthetic_seed.sql"), "output path, or - for stdout")
	flag.Uint64Var(&cfg.Seed, "seed", cfg.Seed, "random seed (same seed => identical output)")
	flag.IntVar(&cfg.Patients, "patients", cfg.Patients, "number of synthetic patients")
	flag.Parse()

	if err := run(cfg, *out); err != nil {
		fmt.Fprintln(os.Stderr, "seedgen:", err)
		os.Exit(1)
	}
}

func run(cfg seed.Config, out string) error {
	ds, err := seed.Generate(cfg)
	if err != nil {
		return err
	}
	var w io.Writer = os.Stdout
	if out != "-" {
		f, err := os.Create(out)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	if err := seed.WriteSQL(w, ds, cfg); err != nil {
		return err
	}
	if out != "-" {
		fmt.Fprintf(os.Stderr, "seedgen: wrote %s (patients=%d charts=%d volumes=%d visits=%d locations=%d)\n",
			out, len(ds.Patients), len(ds.Charts), len(ds.Volumes), len(ds.Visits), len(ds.Locations))
	}
	return nil
}
