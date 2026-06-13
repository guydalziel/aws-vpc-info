package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"golang.org/x/sync/errgroup"
)

type VPCReport struct {
	VPC                   types.Vpc
	Attributes            map[string]string
	DHCPOptions           []types.DhcpOptions
	Subnets               []types.Subnet
	RouteTables           []types.RouteTable
	InternetGateways      []types.InternetGateway
	EgressOnlyGateways    []types.EgressOnlyInternetGateway
	NATGateways           []types.NatGateway
	VPCEndpoints          []types.VpcEndpoint
	NetworkACLs           []types.NetworkAcl
	SecurityGroups        []types.SecurityGroup
	NetworkInterfaces     []types.NetworkInterface
	Instances             []types.Instance
	FlowLogs              []types.FlowLog
	VPCPeeringConnections []types.VpcPeeringConnection
	TransitGatewayVPCs    []types.TransitGatewayVpcAttachment
	VPNGateways           []types.VpnGateway
}

func describeVPC(ctx context.Context, client *ec2.Client, opts Options) (VPCReport, error) {
	vpcID, err := resolveVPC(ctx, client, opts)
	if err != nil {
		return VPCReport{}, err
	}

	vpcs, err := describeVPCByID(ctx, client, vpcID)
	if err != nil {
		return VPCReport{}, err
	}
	if len(vpcs) != 1 {
		return VPCReport{}, fmt.Errorf("expected one VPC for %s, found %d", vpcID, len(vpcs))
	}

	report := VPCReport{VPC: vpcs[0]}
	dhcpOptionsID := aws.ToString(report.VPC.DhcpOptionsId)

	// Each of these calls populates a distinct field of report and is
	// independent of the others, so they run concurrently. errgroup.WithContext
	// cancels the shared context as soon as any call fails, and g.Wait returns
	// the first error encountered.
	g, gctx := errgroup.WithContext(ctx)

	fetch(g, "describe VPC attributes", func() (err error) {
		report.Attributes, err = describeVPCAttributes(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe DHCP options", func() (err error) {
		report.DHCPOptions, err = describeDHCPOptions(gctx, client, dhcpOptionsID)
		return err
	})
	fetch(g, "describe subnets", func() (err error) {
		report.Subnets, err = describeSubnets(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe route tables", func() (err error) {
		report.RouteTables, err = describeRouteTables(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe internet gateways", func() (err error) {
		report.InternetGateways, err = describeInternetGateways(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe egress-only internet gateways", func() (err error) {
		report.EgressOnlyGateways, err = describeEgressOnlyGateways(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe NAT gateways", func() (err error) {
		report.NATGateways, err = describeNATGateways(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe VPC endpoints", func() (err error) {
		report.VPCEndpoints, err = describeVPCEndpointsFull(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe network ACLs", func() (err error) {
		report.NetworkACLs, err = describeNetworkACLs(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe security groups", func() (err error) {
		report.SecurityGroups, err = describeSecurityGroups(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe network interfaces", func() (err error) {
		report.NetworkInterfaces, err = describeNetworkInterfaces(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe instances", func() (err error) {
		report.Instances, err = describeInstances(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe flow logs", func() (err error) {
		report.FlowLogs, err = describeFlowLogs(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe VPC peering connections", func() (err error) {
		report.VPCPeeringConnections, err = describeVPCPeeringConnections(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe transit gateway VPC attachments", func() (err error) {
		report.TransitGatewayVPCs, err = describeTransitGatewayVPCAttachments(gctx, client, vpcID)
		return err
	})
	fetch(g, "describe VPN gateways", func() (err error) {
		report.VPNGateways, err = describeVPNGateways(gctx, client, vpcID)
		return err
	})

	if err := g.Wait(); err != nil {
		return VPCReport{}, err
	}

	sortReport(&report)
	return report, nil
}

// fetch runs task in its own goroutine within g, wrapping any error it
// returns with a description of the API call that failed.
func fetch(g *errgroup.Group, description string, task func() error) {
	g.Go(func() error {
		if err := task(); err != nil {
			return fmt.Errorf("%s: %w", description, err)
		}
		return nil
	})
}
