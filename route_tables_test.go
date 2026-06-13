package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestIsMainRouteTable(t *testing.T) {
	main := types.RouteTable{Associations: []types.RouteTableAssociation{{Main: aws.Bool(true)}}}
	if !isMainRouteTable(main) {
		t.Error("expected main route table to be detected")
	}

	notMain := types.RouteTable{Associations: []types.RouteTableAssociation{{Main: aws.Bool(false), SubnetId: aws.String("subnet-1")}}}
	if isMainRouteTable(notMain) {
		t.Error("expected non-main route table to not be detected as main")
	}

	noAssociations := types.RouteTable{}
	if isMainRouteTable(noAssociations) {
		t.Error("expected route table with no associations to not be detected as main")
	}
}
