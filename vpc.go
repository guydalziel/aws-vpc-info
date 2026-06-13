package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func resolveVPC(ctx context.Context, client *ec2.Client, opts Options) (string, error) {
	if opts.VPCID != "" {
		out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{
			VpcIds: []string{opts.VPCID},
		})
		if err != nil {
			return "", err
		}
		if len(out.Vpcs) != 1 {
			return "", fmt.Errorf("expected one VPC for %s, found %d", opts.VPCID, len(out.Vpcs))
		}
		return aws.ToString(out.Vpcs[0].VpcId), nil
	}

	vpcs, err := findVPCsByTag(ctx, client, "name", opts.VPCName)
	if err != nil {
		return "", err
	}
	if len(vpcs) == 0 {
		vpcs, err = findVPCsByTag(ctx, client, "Name", opts.VPCName)
		if err != nil {
			return "", err
		}
	}

	if len(vpcs) != 1 {
		return "", fmt.Errorf("expected one VPC named %q, found %d", opts.VPCName, len(vpcs))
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
		return nil, err
	}
	return out.Vpcs, nil
}
