package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

// run contains the program logic and returns an error rather than calling
// os.Exit, so it can be invoked directly from tests.
func run(args []string) error {
	opts, err := parseOptions(args)
	if err != nil {
		return fmt.Errorf("%w", usageErr{err})
	}
	if err := opts.validate(); err != nil {
		return usageErr{err}
	}
	sections, err := parseSectionSelection(opts.Sections)
	if err != nil {
		return usageErr{err}
	}

	// Single deadline shared across config resolution and all API calls below.
	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	client, err := newEC2Client(ctx, opts)
	if err != nil {
		return fmt.Errorf("load AWS configuration: %w", err)
	}

	colors := colorizer{enabled: !opts.NoColor && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"}

	if opts.ListVPCs || (opts.VPCID == "" && opts.VPCName == "") {
		vpcs, err := listRegionVPCs(ctx, client)
		if err != nil {
			return err
		}
		printVPCList(vpcs, opts, colors)
		return nil
	}

	report, err := describeVPC(ctx, client, opts)
	if err != nil {
		return err
	}

	printReport(report, opts, colors, sections)
	return nil
}

// usageErr marks errors caused by invalid CLI input (exit code 2) as opposed
// to runtime failures (exit code 1).
type usageErr struct{ err error }

func (e usageErr) Error() string { return e.err.Error() }
func (e usageErr) Unwrap() error { return e.err }

func exitCode(err error) int {
	var u usageErr
	if errors.As(err, &u) {
		return 2
	}
	return 1
}
