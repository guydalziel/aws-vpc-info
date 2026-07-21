// Package vpc fetches an AWS VPC and everything attached to it, and builds
// the Report domain model. It knows nothing about how that model is
// rendered — see the report package for that.
package vpc

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

// NewClient resolves AWS config via the default credential chain (env vars,
// shared config/credentials files, SSO, EC2/ECS instance roles, ...), with
// region and (if set) profile overridden, and returns an *ec2.Client.
func NewClient(ctx context.Context, region, profile string) (*ec2.Client, error) {
	loadOptions := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}

	if profile != "" {
		loadOptions = append(loadOptions, config.WithSharedConfigProfile(profile))
	}

	// May perform network I/O (SSO, STS AssumeRole, IMDS); bounded by ctx.
	cfg, err := config.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	// No I/O; credential providers may resolve lazily on first call.
	return ec2.NewFromConfig(cfg), nil
}
