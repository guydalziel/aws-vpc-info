package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func printDHCPOptionsSection(optionSets []types.DhcpOptions, colors colorizer) {
	section("DHCP Option Sets", colors)
	if len(optionSets) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(optionSets))
	for _, optionSet := range optionSets {
		rows = append(rows, []string{aws.ToString(optionSet.DhcpOptionsId), formatDHCPOptions(optionSet.DhcpConfigurations)})
	}
	printTable([]string{"ID", "Configuration"}, rows)
}

func printSubnetLayersSection(report VPCReport, colors colorizer) {
	section("Subnet Layers", colors)
	layers := buildSubnetLayers(report.Subnets, report.RouteTables)
	if len(layers) == 0 {
		empty()
		return
	}

	for _, group := range layersByName(layers) {
		layerSubnets := group.Subnets
		sort.SliceStable(layerSubnets, func(i, j int) bool {
			if layerSubnets[i].SortKey != layerSubnets[j].SortKey {
				return layerSubnets[i].SortKey < layerSubnets[j].SortKey
			}
			return aws.ToString(layerSubnets[i].Subnet.SubnetId) < aws.ToString(layerSubnets[j].Subnet.SubnetId)
		})

		fmt.Println(colors.bold("  " + group.Name))
		rows := make([][]string, 0, len(layerSubnets))
		for _, item := range layerSubnets {
			subnet := item.Subnet
			rows = append(rows, []string{
				item.SortCIDR,
				aws.ToString(subnet.SubnetId),
				nameOrDash(tagValue(subnet.Tags, "Name")),
				aws.ToString(subnet.AvailabilityZone),
				aws.ToString(subnet.CidrBlock),
				colors.status(string(subnet.State)),
				aws.ToString(item.RouteTable.RouteTableId),
				layerRouteSummary(item.RouteTable),
			})
		}
		printTable([]string{"/24", "Subnet", "Name", "AZ", "CIDR", "State", "Route Table", "Default Route"}, rows)
		fmt.Println()
	}
}

func printVPCTagsSection(tags []types.Tag, colors colorizer) {
	section("VPC Tags", colors)
	printTagTable(tags)
}

func printTagTable(tags []types.Tag) {
	if len(tags) == 0 {
		return
	}
	rows := make([][]string, 0, len(tags))
	for _, tag := range tags {
		rows = append(rows, []string{aws.ToString(tag.Key), aws.ToString(tag.Value)})
	}
	printIndentedTable([]string{"Key", "Value"}, rows)
}

func printSubnetsSection(subnets []types.Subnet, colors colorizer) {
	section(fmt.Sprintf("Subnets (%d)", len(subnets)), colors)
	if len(subnets) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(subnets))
	for _, subnet := range subnets {
		name := tagValue(subnet.Tags, "Name")
		rows = append(rows, []string{
			aws.ToString(subnet.SubnetId),
			nameOrDash(name),
			colors.status(string(subnet.State)),
			aws.ToString(subnet.AvailabilityZone),
			aws.ToString(subnet.CidrBlock),
			joinSubnetIPv6CIDRs(subnet.Ipv6CidrBlockAssociationSet),
			fmt.Sprint(aws.ToInt32(subnet.AvailableIpAddressCount)),
			colors.bool(fmt.Sprint(aws.ToBool(subnet.MapPublicIpOnLaunch))),
			fmt.Sprint(aws.ToBool(subnet.DefaultForAz)),
		})
	}
	printTable([]string{"ID", "Name", "State", "AZ", "IPv4 CIDR", "IPv6 CIDRs", "Free IPv4", "Public", "Default"}, rows)
	fmt.Println()
}

func printGatewaysSection(report VPCReport, colors colorizer) {
	section("Gateways", colors)
	if len(report.InternetGateways)+len(report.EgressOnlyGateways)+len(report.NATGateways)+len(report.VPNGateways) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(report.InternetGateways)+len(report.EgressOnlyGateways)+len(report.NATGateways)+len(report.VPNGateways))
	for _, gateway := range report.InternetGateways {
		rows = append(rows, []string{"internet", aws.ToString(gateway.InternetGatewayId), "-", "-", attachmentStates(gateway.Attachments, colors)})
	}
	for _, gateway := range report.EgressOnlyGateways {
		rows = append(rows, []string{"egress-only", aws.ToString(gateway.EgressOnlyInternetGatewayId), "-", "-", egressOnlyAttachments(gateway.Attachments, colors)})
	}
	for _, gateway := range report.NATGateways {
		rows = append(rows, []string{"nat", aws.ToString(gateway.NatGatewayId), colors.status(string(gateway.State)), aws.ToString(gateway.SubnetId), natAddresses(gateway.NatGatewayAddresses)})
	}
	for _, gateway := range report.VPNGateways {
		rows = append(rows, []string{"vpn", aws.ToString(gateway.VpnGatewayId), colors.status(string(gateway.State)), string(gateway.Type), vpnAttachments(gateway.VpcAttachments, colors)})
	}
	printTable([]string{"Type", "ID", "State", "Subnet/Type", "Details"}, rows)
	fmt.Println()
}

func printEndpointsSection(endpoints []types.VpcEndpoint, colors colorizer) {
	section(fmt.Sprintf("VPC Endpoints (%d)", len(endpoints)), colors)
	if len(endpoints) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		rows = append(rows, []string{
			aws.ToString(endpoint.VpcEndpointId),
			string(endpoint.VpcEndpointType),
			colors.status(string(endpoint.State)),
			aws.ToString(endpoint.ServiceName),
			strings.Join(endpoint.SubnetIds, ", "),
			strings.Join(endpoint.RouteTableIds, ", "),
			endpointSecurityGroups(endpoint.Groups),
			fmt.Sprint(aws.ToBool(endpoint.PrivateDnsEnabled)),
		})
	}
	printTable([]string{"ID", "Type", "State", "Service", "Subnets", "Route Tables", "Security Groups", "DNS"}, rows)
	fmt.Println()
}

func printNetworkInterfacesSection(interfaces []types.NetworkInterface, colors colorizer) {
	section(fmt.Sprintf("Network Interfaces (%d)", len(interfaces)), colors)
	if len(interfaces) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(interfaces))
	for _, eni := range interfaces {
		rows = append(rows, []string{
			aws.ToString(eni.NetworkInterfaceId),
			colors.status(string(eni.Status)),
			string(eni.InterfaceType),
			aws.ToString(eni.SubnetId),
			aws.ToString(eni.PrivateIpAddress),
			publicIP(eni.Association),
			eniAttachment(eni.Attachment),
			eniGroups(eni.Groups),
			aws.ToString(eni.Description),
		})
	}
	printTable([]string{"ID", "Status", "Type", "Subnet", "Private IP", "Public IP", "Attachment", "Groups", "Description"}, rows)
	fmt.Println()
}

func printInstancesSection(instances []types.Instance, colors colorizer) {
	section(fmt.Sprintf("Instances (%d)", len(instances)), colors)
	if len(instances) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(instances))
	for _, instance := range instances {
		name := tagValue(instance.Tags, "Name")
		rows = append(rows, []string{
			aws.ToString(instance.InstanceId),
			nameOrDash(name),
			colors.status(string(instance.State.Name)),
			string(instance.InstanceType),
			aws.ToString(instance.SubnetId),
			aws.ToString(instance.PrivateIpAddress),
			aws.ToString(instance.PublicIpAddress),
		})
	}
	printTable([]string{"ID", "Name", "State", "Type", "Subnet", "Private IP", "Public IP"}, rows)
	fmt.Println()
}

func printConnectivitySection(report VPCReport, colors colorizer) {
	section("VPC Connectivity", colors)
	if len(report.VPCPeeringConnections)+len(report.TransitGatewayVPCs) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(report.VPCPeeringConnections)+len(report.TransitGatewayVPCs))
	for _, connection := range report.VPCPeeringConnections {
		rows = append(rows, []string{"peering", aws.ToString(connection.VpcPeeringConnectionId), colors.status(string(connection.Status.Code)), aws.ToString(connection.RequesterVpcInfo.VpcId), aws.ToString(connection.AccepterVpcInfo.VpcId), "-"})
	}
	for _, attachment := range report.TransitGatewayVPCs {
		rows = append(rows, []string{"tgw", aws.ToString(attachment.TransitGatewayAttachmentId), colors.status(string(attachment.State)), "-", aws.ToString(attachment.TransitGatewayId), strings.Join(attachment.SubnetIds, ", ")})
	}
	printTable([]string{"Type", "ID", "State", "Requester", "Accepter/TGW", "Subnets"}, rows)
	fmt.Println()
}

func printFlowLogsSection(logs []types.FlowLog, colors colorizer) {
	section(fmt.Sprintf("Flow Logs (%d)", len(logs)), colors)
	if len(logs) == 0 {
		empty()
		return
	}
	rows := make([][]string, 0, len(logs))
	for _, flowLog := range logs {
		rows = append(rows, []string{aws.ToString(flowLog.FlowLogId), colors.status(aws.ToString(flowLog.FlowLogStatus)), string(flowLog.TrafficType), flowLogDestination(flowLog)})
	}
	printTable([]string{"ID", "Status", "Traffic", "Destination"}, rows)
	fmt.Println()
}
