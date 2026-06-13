package main

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func printReport(report VPCReport, opts Options, colors colorizer, selected sectionSet) {
	if selected.has("overview") {
		fmt.Println()
		printOverview(report, colors, false)
	}
	if selected.has("tags") {
		printVPCTagsSection(report.VPC.Tags, colors)
	}
	if selected.has("dhcp-options") {
		printDHCPOptionsSection(report.DHCPOptions, colors)
	}
	if selected.has("subnet-layers") {
		printSubnetLayersSection(report, colors)
	}
	if selected.has("subnets") {
		printSubnetsSection(report.Subnets, colors)
	}
	if selected.has("route-tables") {
		printRouteTablesSection(report.RouteTables, report.Subnets, colors)
	}
	if selected.has("gateways") {
		printGatewaysSection(report, colors)
	}
	if selected.has("endpoints") {
		printEndpointsSection(report.VPCEndpoints, colors)
	}
	if selected.has("network-acls") {
		printNetworkACLsSection(report.NetworkACLs, report.Subnets, colors)
	}
	if selected.has("security-groups") {
		printSecurityGroupsSection(report.SecurityGroups, colors)
	}
	if selected.has("network-interfaces") {
		printNetworkInterfacesSection(report.NetworkInterfaces, colors)
	}
	if selected.has("instances") {
		printInstancesSection(report.Instances, colors)
	}
	if selected.has("connectivity") {
		printConnectivitySection(report, colors)
	}
	if selected.has("flow-logs") {
		printFlowLogsSection(report.FlowLogs, colors)
	}
}

func printVPCList(vpcs []types.Vpc, opts Options, colors colorizer) {
	pageHeader("VPCs in "+opts.Region, colors)
	if len(vpcs) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(vpcs))
	for _, vpc := range vpcs {
		rows = append(rows, []string{
			aws.ToString(vpc.VpcId),
			nameOrDash(tagValue(vpc.Tags, "Name")),
			colors.status(string(vpc.State)),
			aws.ToString(vpc.CidrBlock),
			joinIPv6CIDRs(vpc.Ipv6CidrBlockAssociationSet),
			fmt.Sprint(aws.ToBool(vpc.IsDefault)),
			string(vpc.InstanceTenancy),
			aws.ToString(vpc.DhcpOptionsId),
			aws.ToString(vpc.OwnerId),
			fmt.Sprint(len(vpc.Tags)),
		})
	}
	printTable([]string{"VPC", "Name", "State", "IPv4 CIDR", "IPv6 CIDRs", "Default", "Tenancy", "DHCP Options", "Owner", "Tags"}, rows)
	fmt.Println()
	fmt.Println("Describe one:")
	fmt.Printf("  ./describe_vpc -region %s -vpc-id <vpc-id>\n", opts.Region)
	fmt.Printf("  ./describe_vpc -region %s -name <Name tag>\n", opts.Region)
}

func printOverview(report VPCReport, colors colorizer, showHeader bool) {
	if showHeader {
		section("Overview", colors)
	}
	rows := [][]string{
		{"VPC ID", aws.ToString(report.VPC.VpcId)},
		{"Name", nameOrDash(tagValue(report.VPC.Tags, "Name"))},
		{"State", colors.status(string(report.VPC.State))},
		{"CIDR", aws.ToString(report.VPC.CidrBlock)},
		{"IPv6 CIDRs", joinIPv6CIDRs(report.VPC.Ipv6CidrBlockAssociationSet)},
		{"Tenancy", string(report.VPC.InstanceTenancy)},
		{"Default VPC", fmt.Sprint(aws.ToBool(report.VPC.IsDefault))},
		{"DHCP options", aws.ToString(report.VPC.DhcpOptionsId)},
	}
	for _, key := range sortedKeys(report.Attributes) {
		rows = append(rows, []string{key, colors.bool(report.Attributes[key])})
	}
	printRows(rows)

	// fmt.Println()
}
