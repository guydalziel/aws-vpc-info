package report

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"

	"describe_vpc/internal/vpc"
)

// PrintReport prints the sections of report selected by selected, in a
// fixed order (overview first, flow logs last), to stdout.
func PrintReport(report vpc.Report, colors Colorizer, selected SectionSet) {
	if selected.Has("overview") {
		fmt.Println()
		printOverview(report, colors, false)
	}
	if selected.Has("tags") {
		printVPCTagsSection(report.VPC.Tags, colors)
	}
	if selected.Has("dhcp-options") {
		printDHCPOptionsSection(report.DHCPOptions, colors)
	}
	if selected.Has("subnet-layers") {
		printSubnetLayersSection(report, colors)
	}
	if selected.Has("subnets") {
		printSubnetsSection(report.Subnets, colors)
	}
	if selected.Has("route-tables") {
		printRouteTablesSection(report.RouteTables, report.Subnets, colors)
	}
	if selected.Has("gateways") {
		printGatewaysSection(report, colors)
	}
	if selected.Has("endpoints") {
		printEndpointsSection(report.VPCEndpoints, colors)
	}
	if selected.Has("network-acls") {
		printNetworkACLsSection(report.NetworkACLs, report.Subnets, colors)
	}
	if selected.Has("security-groups") {
		printSecurityGroupsSection(report.SecurityGroups, colors)
	}
	if selected.Has("network-interfaces") {
		printNetworkInterfacesSection(report.NetworkInterfaces, colors)
	}
	if selected.Has("instances") {
		printInstancesSection(report.Instances, colors)
	}
	if selected.Has("connectivity") {
		printConnectivitySection(report, colors)
	}
	if selected.Has("flow-logs") {
		printFlowLogsSection(report.FlowLogs, colors)
	}
}

// PrintVPCList prints a table of vpcs found in region, or a hint to run
// -list-vpcs if there are none.
func PrintVPCList(vpcs []types.Vpc, region string, colors Colorizer) {
	pageHeader("VPCs in "+region, colors)
	if len(vpcs) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(vpcs))
	for _, v := range vpcs {
		rows = append(rows, []string{
			aws.ToString(v.VpcId),
			nameOrDash(tagValue(v.Tags, "Name")),
			colors.status(string(v.State)),
			aws.ToString(v.CidrBlock),
			joinIPv6CIDRs(v.Ipv6CidrBlockAssociationSet),
			fmt.Sprint(aws.ToBool(v.IsDefault)),
			string(v.InstanceTenancy),
			aws.ToString(v.DhcpOptionsId),
			aws.ToString(v.OwnerId),
			fmt.Sprint(len(v.Tags)),
		})
	}
	printTable([]string{"VPC", "Name", "State", "IPv4 CIDR", "IPv6 CIDRs", "Default", "Tenancy", "DHCP Options", "Owner", "Tags"}, rows)
	fmt.Println()
	fmt.Println("Describe one:")
	fmt.Printf("  ./describe_vpc -region %s -vpc-id <vpc-id>\n", region)
	fmt.Printf("  ./describe_vpc -region %s -name <Name tag>\n", region)
}

func printOverview(report vpc.Report, colors Colorizer, showHeader bool) {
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
}
