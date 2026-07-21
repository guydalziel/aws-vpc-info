// Command describe_vpc prints a detailed report of an AWS VPC and everything
// attached to it (subnets, route tables, gateways, security groups, and
// more), or lists the VPCs available in a region.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"describe_vpc/internal/report"
	"describe_vpc/internal/vpc"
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
	sections, err := report.ParseSectionSelection(opts.Sections)
	if err != nil {
		return usageErr{err}
	}

	// Single deadline shared across config resolution and all API calls below.
	ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
	defer cancel()

	client, err := vpc.NewClient(ctx, opts.Region, opts.Profile)
	if err != nil {
		return err
	}

	colors := report.NewColorizer(!opts.NoColor && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb")

	if opts.ListVPCs || (opts.VPCID == "" && opts.VPCName == "") {
		vpcs, err := vpc.ListRegionVPCs(ctx, client)
		if err != nil {
			return err
		}
		report.PrintVPCList(vpcs, opts.Region, colors)
		return nil
	}

	vpcReport, err := vpc.DescribeVPC(ctx, client, opts.VPCID, opts.VPCName)
	if err != nil {
		return err
	}

	report.PrintReport(vpcReport, colors, sections)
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
