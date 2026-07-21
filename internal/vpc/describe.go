package vpc

import (
	"context"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// ListRegionVPCs returns every VPC in the client's configured region, sorted
// by Name tag then VPC ID.
func ListRegionVPCs(ctx context.Context, client *ec2.Client) ([]types.Vpc, error) {
	var vpcs []types.Vpc
	paginator := ec2.NewDescribeVpcsPaginator(client, &ec2.DescribeVpcsInput{})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list VPCs: %w", err)
		}
		vpcs = append(vpcs, out.Vpcs...)
	}
	sort.SliceStable(vpcs, func(i, j int) bool {
		iName := tagValue(vpcs[i].Tags, "Name")
		jName := tagValue(vpcs[j].Tags, "Name")
		if iName != jName {
			return iName < jName
		}
		return aws.ToString(vpcs[i].VpcId) < aws.ToString(vpcs[j].VpcId)
	})
	return vpcs, nil
}

func describeVPCByID(ctx context.Context, client *ec2.Client, vpcID string) ([]types.Vpc, error) {
	out, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{VpcIds: []string{vpcID}})
	if err != nil {
		return nil, fmt.Errorf("describe VPC %s: %w", vpcID, err)
	}
	return out.Vpcs, nil
}

func describeVPCAttributes(ctx context.Context, client *ec2.Client, vpcID string) (map[string]string, error) {
	names := map[string]types.VpcAttributeName{
		"dns support":                   types.VpcAttributeNameEnableDnsSupport,
		"dns hostnames":                 types.VpcAttributeNameEnableDnsHostnames,
		"network address usage metrics": types.VpcAttributeNameEnableNetworkAddressUsageMetrics,
	}
	attributes := make(map[string]string, len(names))
	for label, name := range names {
		out, err := client.DescribeVpcAttribute(ctx, &ec2.DescribeVpcAttributeInput{
			Attribute: name,
			VpcId:     aws.String(vpcID),
		})
		if err != nil {
			return nil, fmt.Errorf("describe VPC attribute %q: %w", label, err)
		}
		switch name {
		case types.VpcAttributeNameEnableDnsSupport:
			attributes[label] = fmt.Sprint(aws.ToBool(out.EnableDnsSupport.Value))
		case types.VpcAttributeNameEnableDnsHostnames:
			attributes[label] = fmt.Sprint(aws.ToBool(out.EnableDnsHostnames.Value))
		case types.VpcAttributeNameEnableNetworkAddressUsageMetrics:
			attributes[label] = fmt.Sprint(aws.ToBool(out.EnableNetworkAddressUsageMetrics.Value))
		}
	}
	return attributes, nil
}

func describeDHCPOptions(ctx context.Context, client *ec2.Client, dhcpOptionsID string) ([]types.DhcpOptions, error) {
	if dhcpOptionsID == "" {
		return nil, nil
	}
	out, err := client.DescribeDhcpOptions(ctx, &ec2.DescribeDhcpOptionsInput{
		DhcpOptionsIds: []string{dhcpOptionsID},
	})
	if err != nil {
		return nil, fmt.Errorf("describe DHCP options %s: %w", dhcpOptionsID, err)
	}
	return out.DhcpOptions, nil
}

func describeInternetGateways(ctx context.Context, client *ec2.Client, vpcID string) ([]types.InternetGateway, error) {
	var gateways []types.InternetGateway
	paginator := ec2.NewDescribeInternetGatewaysPaginator(client, &ec2.DescribeInternetGatewaysInput{
		Filters: []types.Filter{{Name: aws.String("attachment.vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe internet gateways: %w", err)
		}
		gateways = append(gateways, out.InternetGateways...)
	}
	return gateways, nil
}

func describeEgressOnlyGateways(ctx context.Context, client *ec2.Client, vpcID string) ([]types.EgressOnlyInternetGateway, error) {
	var gateways []types.EgressOnlyInternetGateway
	paginator := ec2.NewDescribeEgressOnlyInternetGatewaysPaginator(client, &ec2.DescribeEgressOnlyInternetGatewaysInput{
		Filters: []types.Filter{{Name: aws.String("attachment.vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe egress-only internet gateways: %w", err)
		}
		gateways = append(gateways, out.EgressOnlyInternetGateways...)
	}
	return gateways, nil
}

func describeNATGateways(ctx context.Context, client *ec2.Client, vpcID string) ([]types.NatGateway, error) {
	var gateways []types.NatGateway
	paginator := ec2.NewDescribeNatGatewaysPaginator(client, &ec2.DescribeNatGatewaysInput{
		Filter: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe NAT gateways: %w", err)
		}
		gateways = append(gateways, out.NatGateways...)
	}
	return gateways, nil
}

func describeVPCEndpointsFull(ctx context.Context, client *ec2.Client, vpcID string) ([]types.VpcEndpoint, error) {
	var endpoints []types.VpcEndpoint
	paginator := ec2.NewDescribeVpcEndpointsPaginator(client, &ec2.DescribeVpcEndpointsInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe VPC endpoints: %w", err)
		}
		endpoints = append(endpoints, out.VpcEndpoints...)
	}
	return endpoints, nil
}

func describeNetworkACLs(ctx context.Context, client *ec2.Client, vpcID string) ([]types.NetworkAcl, error) {
	var acls []types.NetworkAcl
	paginator := ec2.NewDescribeNetworkAclsPaginator(client, &ec2.DescribeNetworkAclsInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe network ACLs: %w", err)
		}
		acls = append(acls, out.NetworkAcls...)
	}
	return acls, nil
}

func describeSecurityGroups(ctx context.Context, client *ec2.Client, vpcID string) ([]types.SecurityGroup, error) {
	var groups []types.SecurityGroup
	paginator := ec2.NewDescribeSecurityGroupsPaginator(client, &ec2.DescribeSecurityGroupsInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe security groups: %w", err)
		}
		groups = append(groups, out.SecurityGroups...)
	}
	return groups, nil
}

func describeNetworkInterfaces(ctx context.Context, client *ec2.Client, vpcID string) ([]types.NetworkInterface, error) {
	var interfaces []types.NetworkInterface
	paginator := ec2.NewDescribeNetworkInterfacesPaginator(client, &ec2.DescribeNetworkInterfacesInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe network interfaces: %w", err)
		}
		interfaces = append(interfaces, out.NetworkInterfaces...)
	}
	return interfaces, nil
}

func describeInstances(ctx context.Context, client *ec2.Client, vpcID string) ([]types.Instance, error) {
	var instances []types.Instance
	paginator := ec2.NewDescribeInstancesPaginator(client, &ec2.DescribeInstancesInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe instances: %w", err)
		}
		for _, reservation := range out.Reservations {
			instances = append(instances, reservation.Instances...)
		}
	}
	return instances, nil
}

func describeFlowLogs(ctx context.Context, client *ec2.Client, vpcID string) ([]types.FlowLog, error) {
	var logs []types.FlowLog
	paginator := ec2.NewDescribeFlowLogsPaginator(client, &ec2.DescribeFlowLogsInput{
		Filter: []types.Filter{{Name: aws.String("resource-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe flow logs: %w", err)
		}
		logs = append(logs, out.FlowLogs...)
	}
	return logs, nil
}

func describeVPCPeeringConnections(ctx context.Context, client *ec2.Client, vpcID string) ([]types.VpcPeeringConnection, error) {
	var connections []types.VpcPeeringConnection
	for _, filterName := range []string{"requester-vpc-info.vpc-id", "accepter-vpc-info.vpc-id"} {
		paginator := ec2.NewDescribeVpcPeeringConnectionsPaginator(client, &ec2.DescribeVpcPeeringConnectionsInput{
			Filters: []types.Filter{{Name: aws.String(filterName), Values: []string{vpcID}}},
		})
		for paginator.HasMorePages() {
			out, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, fmt.Errorf("describe VPC peering connections: %w", err)
			}
			connections = append(connections, out.VpcPeeringConnections...)
		}
	}
	return dedupePeeringConnections(connections), nil
}

func describeTransitGatewayVPCAttachments(ctx context.Context, client *ec2.Client, vpcID string) ([]types.TransitGatewayVpcAttachment, error) {
	var attachments []types.TransitGatewayVpcAttachment
	paginator := ec2.NewDescribeTransitGatewayVpcAttachmentsPaginator(client, &ec2.DescribeTransitGatewayVpcAttachmentsInput{
		Filters: []types.Filter{{Name: aws.String("vpc-id"), Values: []string{vpcID}}},
	})
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe transit gateway VPC attachments: %w", err)
		}
		attachments = append(attachments, out.TransitGatewayVpcAttachments...)
	}
	return attachments, nil
}

func describeVPNGateways(ctx context.Context, client *ec2.Client, vpcID string) ([]types.VpnGateway, error) {
	out, err := client.DescribeVpnGateways(ctx, &ec2.DescribeVpnGatewaysInput{
		Filters: []types.Filter{{Name: aws.String("attachment.vpc-id"), Values: []string{vpcID}}},
	})
	if err != nil {
		return nil, fmt.Errorf("describe VPN gateways: %w", err)
	}
	return out.VpnGateways, nil
}

func dedupePeeringConnections(connections []types.VpcPeeringConnection) []types.VpcPeeringConnection {
	seen := make(map[string]bool, len(connections))
	deduped := make([]types.VpcPeeringConnection, 0, len(connections))
	for _, connection := range connections {
		id := aws.ToString(connection.VpcPeeringConnectionId)
		if seen[id] {
			continue
		}
		seen[id] = true
		deduped = append(deduped, connection)
	}
	return deduped
}
