package vpc

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// ResolveVPC returns the ID of the VPC identified by vpcID (used as-is once
// confirmed to exist) or by vpcName (matched against a "Name" or "name" tag).
// Exactly one of vpcID or vpcName must be non-empty — callers are expected to
// have already enforced that (see cmd/describe_vpc's Options.validate).
func ResolveVPC(ctx context.Context, client *ec2.Client, vpcID, vpcName string) (string, error) {
	if vpcID != "" {
		out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
			VpcIds: []string{vpcID},
		})
		if err != nil {
			return "", fmt.Errorf("describe VPC %s: %w", vpcID, err)
		}
		if len(out.Vpcs) != 1 {
			return "", fmt.Errorf("expected one VPC for %s, found %d", vpcID, len(out.Vpcs))
		}
		return aws.ToString(out.Vpcs[0].VpcId), nil
	}

	vpcs, err := findVPCsByTag(ctx, client, "name", vpcName)
	if err != nil {
		return "", err
	}
	if len(vpcs) == 0 {
		vpcs, err = findVPCsByTag(ctx, client, "Name", vpcName)
		if err != nil {
			return "", err
		}
	}

	if len(vpcs) != 1 {
		return "", fmt.Errorf("expected one VPC named %q, found %d", vpcName, len(vpcs))
	}

	return aws.ToString(vpcs[0].VpcId), nil
}

func findVPCsByTag(ctx context.Context, client *ec2.Client, key string, value string) ([]types.Vpc, error) {
	out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
		Filters: []types.Filter{
			{
				Name:   aws.String("tag:" + key),
				Values: []string{value},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("find VPC by tag %s=%q: %w", key, value, err)
	}
	return out.Vpcs, nil
}
