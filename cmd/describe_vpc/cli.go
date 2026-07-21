package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"describe_vpc/internal/report"
)

// Options holds the parsed command-line flags for a single run.
type Options struct {
	VPCID    string
	VPCName  string
	Region   string
	Profile  string
	Sections string

	ListVPCs bool
	NoColor  bool
	Timeout  time.Duration
}

func parseOptions(args []string) (Options, error) {
	opts := Options{
		Region:  os.Getenv("AWS_REGION"),
		Profile: os.Getenv("AWS_PROFILE"),
		Timeout: 2 * time.Minute,
	}

	fs := flag.NewFlagSet("describe_vpc", flag.ContinueOnError)
	fs.StringVar(&opts.VPCID, "vpc-id", "", "VPC ID to describe")
	fs.StringVar(&opts.VPCName, "name", "", "VPC Name tag to describe when vpc-id is not provided")
	fs.StringVar(&opts.Region, "region", opts.Region, "AWS region")
	fs.StringVar(&opts.Profile, "profile", opts.Profile, "AWS shared config profile")
	fs.StringVar(&opts.Sections, "sections", "", "comma-separated sections: default, all, "+strings.Join(report.AllSectionNames(), ", "))
	fs.BoolVar(&opts.ListVPCs, "list-vpcs", false, "list VPCs in the selected AWS region")
	fs.BoolVar(&opts.NoColor, "no-color", false, "disable ANSI colors")
	fs.DurationVar(&opts.Timeout, "timeout", opts.Timeout, "overall timeout")

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}

	return opts, nil
}

func (o Options) validate() error {
	if o.ListVPCs && (o.VPCID != "" || o.VPCName != "") {
		return fmt.Errorf("use -list-vpcs without -vpc-id or -name")
	}

	if o.VPCID != "" && o.VPCName != "" {
		return fmt.Errorf("set only one of -vpc-id or -name")
	}

	if o.Region == "" {
		return fmt.Errorf("set -region or AWS_REGION")
	}

	if o.Timeout <= 0 {
		return fmt.Errorf("-timeout must be positive")
	}

	return nil
}
