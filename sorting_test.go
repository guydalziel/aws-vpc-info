package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestSortReport(t *testing.T) {
	report := VPCReport{
		Subnets: []types.Subnet{
			{SubnetId: aws.String("subnet-b")},
			{SubnetId: aws.String("subnet-a")},
		},
		RouteTables: []types.RouteTable{
			{RouteTableId: aws.String("rtb-2")},
			{RouteTableId: aws.String("rtb-1")},
		},
		SecurityGroups: []types.SecurityGroup{
			{GroupId: aws.String("sg-2")},
			{GroupId: aws.String("sg-1")},
		},
	}

	sortReport(&report)

	if got, want := aws.ToString(report.Subnets[0].SubnetId), "subnet-a"; got != want {
		t.Errorf("Subnets[0] = %q, want %q", got, want)
	}
	if got, want := aws.ToString(report.RouteTables[0].RouteTableId), "rtb-1"; got != want {
		t.Errorf("RouteTables[0] = %q, want %q", got, want)
	}
	if got, want := aws.ToString(report.SecurityGroups[0].GroupId), "sg-1"; got != want {
		t.Errorf("SecurityGroups[0] = %q, want %q", got, want)
	}
}
