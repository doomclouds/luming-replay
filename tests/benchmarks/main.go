package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type options struct {
	label, cpu, out string
	count           int
	comparison      bool
}

func (o options) measure(ctx context.Context) (r report, err error) {
	dir, err := os.MkdirTemp("", "luming-replay-bench-")
	if err != nil {
		return r, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	r = report{Schema: schema, Label: o.label, Taken: time.Now().UTC(), Count: o.count, Protocol: method()}
	r.Revision, err = sourceRevision(ctx)
	if err != nil {
		return r, err
	}
	f, err := generate(ctx, dir)
	if err != nil {
		return r, err
	}
	r.Machine, err = machine(ctx, o.cpu, f)
	if err != nil {
		return r, err
	}
	r.Results, err = f.collect(ctx, o.count)
	if err != nil {
		return r, err
	}
	current, err := sourceRevision(ctx)
	if err != nil {
		return r, err
	}
	if r.Revision != current {
		return r, errors.New("source changed during measurement")
	}
	return r, r.validate()
}

func (o options) valid() bool {
	return validName(o.label) && validName(o.cpu) && o.count >= 1 && o.count <= maxSamples
}

func (o options) execute(ctx context.Context, paths []string) ([]report, error) {
	if !o.comparison {
		if len(paths) > 0 {
			return nil, errors.New("unexpected positional arguments")
		}
		if !o.valid() {
			return nil, errors.New("provide -label, -cpu and -samples (1–30)")
		}
		r, err := o.measure(ctx)
		return []report{r}, err
	}
	if len(paths) < 2 || len(paths) > 12 {
		return nil, errors.New("provide 2–12 report files, baseline first")
	}
	var reports []report
	for _, path := range paths {
		r, err := load(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		reports = append(reports, r)
	}
	return reports, compare(reports)
}

func save(root *os.Root, dir string, reports []report) error {
	summaryView := buildView(reports)
	var payload any = reports[0]
	if len(reports) > 1 {
		payload = summaryView
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	page, err := render(summaryView)
	if err != nil {
		return err
	}
	if err = root.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err = root.WriteFile(filepath.Join(dir, "report.json"), data, 0600); err != nil {
		return err
	}
	return root.WriteFile(filepath.Join(dir, "report.html"), page, 0600)
}

func outputDirectory(out string) (string, error) {
	name, ok := strings.CutPrefix(filepath.ToSlash(out), "artifacts/benchmarks/")
	if !ok || !validName(name) || !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return "", errors.New("use -out artifacts/benchmarks/NAME")
	}
	return filepath.Join("artifacts", "benchmarks", name), nil
}

func run(ctx context.Context, args []string) (err error) {
	var o options
	flags := flag.NewFlagSet("benchmarks", flag.ContinueOnError)
	flags.StringVar(&o.label, "label", "", "run label")
	flags.StringVar(&o.cpu, "cpu", "", "CPU model supplied by operator")
	flags.StringVar(&o.out, "out", "", "new directory artifacts/benchmarks/NAME")
	flags.IntVar(&o.count, "samples", 5, "measurements per scenario")
	flags.BoolVar(&o.comparison, "compare", false, "compare 2–12 reports, baseline first")
	if err = flags.Parse(args); err != nil {
		return err
	}
	dir, err := outputDirectory(o.out)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if _, err = root.Lstat(dir); err == nil {
		return os.ErrExist
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	reports, err := o.execute(ctx, flags.Args())
	if err != nil {
		return err
	}
	if err = root.MkdirAll("artifacts/benchmarks", 0700); err != nil {
		return err
	}
	return save(root, dir, reports)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	err := run(ctx, os.Args[1:])
	cancel()
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
