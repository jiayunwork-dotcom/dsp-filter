package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"dsp-filter/internal/api"
	"dsp-filter/internal/design"
	"dsp-filter/internal/response"
	"dsp-filter/internal/zplane"
)

//go:embed web/*
var webFS embed.FS

//go:embed example/*
var exampleFS embed.FS

func main() {
	if len(os.Args) < 2 {
		fail(errors.New("missing subcommand; use serve|design|response|zplane"))
	}
	switch os.Args[1] {
	case "serve":
		runServe(os.Args[2:])
	case "design":
		runDesign(os.Args[2:])
	case "response":
		runResponse(os.Args[2:])
	case "zplane":
		runZPlane(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Fprintln(os.Stderr, "usage: dsp-filter serve [-addr :8080] | design ... | response <spec.json> | zplane <spec.json>")
		os.Exit(0)
	default:
		fail(fmt.Errorf("unknown subcommand %q", os.Args[1]))
	}
}

func runServe(args []string) {
	flagSet := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := flagSet.String("addr", ":8080", "listen address")
	flagSet.Parse(args)
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}
	examples, err := fs.Sub(exampleFS, "example")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("dsp-filter listening on %s", api.FormatAddr(*addr))
	if err := http.ListenAndServe(*addr, api.New(web, examples)); err != nil {
		log.Fatal(err)
	}
}

func runDesign(args []string) {
	fs := flag.NewFlagSet("design", flag.ExitOnError)
	kind := fs.String("kind", "fir", "fir or iir")
	order := fs.Int("order", 30, "filter order")
	cutoff := fs.Float64("cutoff", 0.2, "normalized cutoff in (0, 0.5)")
	window := fs.String("window", "hamming", "fir window: rect/hann/hamming")
	fs.Parse(args)
	f, err := design.Design(&design.DesignSpec{
		Kind: design.Kind(*kind), Order: *order, Cutoff: *cutoff, Window: *window,
	})
	if err != nil {
		fail(err)
	}
	fmt.Printf("kind=%s order=%d\n", f.Kind, f.Order())
	fmt.Printf("b = %v\n", f.B)
	fmt.Printf("a = %v\n", f.A)
}

func runResponse(args []string) {
	if len(args) < 1 {
		fail(errors.New("response requires a spec file path"))
	}
	f, err := loadFilter(args[0])
	if err != nil {
		fail(err)
	}
	res, err := response.Compute(f.B, f.A, response.Grid(128))
	if err != nil {
		fail(err)
	}
	pass := passbandCheck(res.MagnitudeDB, 0.2, 3)
	fmt.Printf("points=%d passband@0.2dB=%.4g 3dB@fc=%v\n", len(res.Freq), res.MagnitudeDB[51], pass)
	fmt.Printf("group delay avg = %.4g samples\n", avg(res.GroupDelay))
}

func runZPlane(args []string) {
	if len(args) < 1 {
		fail(errors.New("zplane requires a spec file path"))
	}
	f, err := loadFilter(args[0])
	if err != nil {
		fail(err)
	}
	zp := zplane.ZeroPoles(f.B, f.A)
	fmt.Printf("zeros=%d poles=%d stable=%v\n", len(zp.Zeros), len(zp.Poles), zp.Stable)
}

func loadFilter(path string) (*design.Filter, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f design.Filter
	if err := json.Unmarshal(data, &f); err == nil && len(f.B) > 0 {
		return &f, nil
	}
	var spec design.DesignSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	return design.Design(&spec)
}

func avg(v []float64) float64 {
	sum := 0.0
	for _, x := range v {
		sum += x
	}
	return sum / float64(len(v))
}

func passbandCheck(mag []float64, cutoff float64, tol float64) bool {
	idx := int(cutoff * float64(len(mag)-1) * 2)
	if idx >= len(mag) {
		idx = len(mag) - 1
	}
	return mag[idx] > -tol
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "dsp-filter: "+err.Error())
	os.Exit(1)
}
