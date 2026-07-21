package vpc

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"golang.org/x/sync/errgroup"
)

// Report is a VPC and everything the fetch layer found attached to it.
type Report struct {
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

// DescribeVPC resolves vpcID/vpcName to a single VPC (see ResolveVPC) and
// fetches every attached resource concurrently.
func DescribeVPC(ctx context.Context, client *ec2.Client, vpcID, vpcName string) (Report, error) {
	resolvedID, err := ResolveVPC(ctx, client, vpcID, vpcName)
	if err != nil {
		return Report{}, err
	}

	vpcs, err := describeVPCByID(ctx, client, resolvedID)
	if err != nil {
		return Report{}, err
	}
	if len(vpcs) != 1 {
		return Report{}, fmt.Errorf("expected one VPC for %s, found %d", resolvedID, len(vpcs))
	}

	report := Report{VPC: vpcs[0]}
	dhcpOptionsID := aws.ToString(report.VPC.DhcpOptionsId)

	// Each of these calls populates a distinct field of report and is
	// independent of the others, so they run concurrently. errgroup.WithContext
	// cancels the shared context as soon as any call fails, and g.Wait returns
	// the first error encountered.
	g, gctx := errgroup.WithContext(ctx)

	fetch(g, func() (err error) {
		report.Attributes, err = describeVPCAttributes(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.DHCPOptions, err = describeDHCPOptions(gctx, client, dhcpOptionsID)
		return err
	})
	fetch(g, func() (err error) {
		report.Subnets, err = describeSubnets(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.RouteTables, err = describeRouteTables(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.InternetGateways, err = describeInternetGateways(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.EgressOnlyGateways, err = describeEgressOnlyGateways(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.NATGateways, err = describeNATGateways(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.VPCEndpoints, err = describeVPCEndpointsFull(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.NetworkACLs, err = describeNetworkACLs(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.SecurityGroups, err = describeSecurityGroups(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.NetworkInterfaces, err = describeNetworkInterfaces(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.Instances, err = describeInstances(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.FlowLogs, err = describeFlowLogs(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.VPCPeeringConnections, err = describeVPCPeeringConnections(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.TransitGatewayVPCs, err = describeTransitGatewayVPCAttachments(gctx, client, resolvedID)
		return err
	})
	fetch(g, func() (err error) {
		report.VPNGateways, err = describeVPNGateways(gctx, client, resolvedID)
		return err
	})

	if err := g.Wait(); err != nil {
		return Report{}, err
	}

	sortReport(&report)
	return report, nil
}

// fetch runs task in its own goroutine within g. Each describeXxx function
// already wraps its own error with a description of the API call that
// failed (see describe.go), so fetch doesn't need to add another layer.
func fetch(g *errgroup.Group, task func() error) {
	g.Go(task)
}
