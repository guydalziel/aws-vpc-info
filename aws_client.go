package main

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

// newEC2Client resolves AWS config via the default credential chain, with
// region/profile overridden from opts, and returns an *ec2.Client.
func newEC2Client(ctx context.Context, opts Options) (*ec2.Client, error) {
	loadOptions := []func(*config.LoadOptions) error{
		config.WithRegion(opts.Region),
	}

	if opts.Profile != "" {
		loadOptions = append(loadOptions, config.WithSharedConfigProfile(opts.Profile))
	}

	// May perform network I/O (SSO, STS AssumeRole, IMDS); bounded by ctx.
	cfg, err := config.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, err
	}

	// No I/O; credential providers may resolve lazily on first call.
	return ec2.NewFromConfig(cfg), nil
}
