package main

import (
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func sortReport(report *VPCReport) {
	sort.Slice(report.Subnets, func(i, j int) bool {
		return aws.ToString(report.Subnets[i].SubnetId) < aws.ToString(report.Subnets[j].SubnetId)
	})
	sort.Slice(report.RouteTables, func(i, j int) bool {
		return aws.ToString(report.RouteTables[i].RouteTableId) < aws.ToString(report.RouteTables[j].RouteTableId)
	})
	sort.Slice(report.InternetGateways, func(i, j int) bool {
		return aws.ToString(report.InternetGateways[i].InternetGatewayId) < aws.ToString(report.InternetGateways[j].InternetGatewayId)
	})
	sort.Slice(report.EgressOnlyGateways, func(i, j int) bool {
		return aws.ToString(report.EgressOnlyGateways[i].EgressOnlyInternetGatewayId) < aws.ToString(report.EgressOnlyGateways[j].EgressOnlyInternetGatewayId)
	})
	sort.Slice(report.NATGateways, func(i, j int) bool {
		return aws.ToString(report.NATGateways[i].NatGatewayId) < aws.ToString(report.NATGateways[j].NatGatewayId)
	})
	sort.Slice(report.VPCEndpoints, func(i, j int) bool {
		return aws.ToString(report.VPCEndpoints[i].VpcEndpointId) < aws.ToString(report.VPCEndpoints[j].VpcEndpointId)
	})
	sort.Slice(report.NetworkACLs, func(i, j int) bool {
		return aws.ToString(report.NetworkACLs[i].NetworkAclId) < aws.ToString(report.NetworkACLs[j].NetworkAclId)
	})
	sort.Slice(report.SecurityGroups, func(i, j int) bool {
		return aws.ToString(report.SecurityGroups[i].GroupId) < aws.ToString(report.SecurityGroups[j].GroupId)
	})
	sort.Slice(report.NetworkInterfaces, func(i, j int) bool {
		return aws.ToString(report.NetworkInterfaces[i].NetworkInterfaceId) < aws.ToString(report.NetworkInterfaces[j].NetworkInterfaceId)
	})
	sort.Slice(report.Instances, func(i, j int) bool {
		return aws.ToString(report.Instances[i].InstanceId) < aws.ToString(report.Instances[j].InstanceId)
	})
	sort.Slice(report.FlowLogs, func(i, j int) bool {
		return aws.ToString(report.FlowLogs[i].FlowLogId) < aws.ToString(report.FlowLogs[j].FlowLogId)
	})
	sort.Slice(report.VPCPeeringConnections, func(i, j int) bool {
		return aws.ToString(report.VPCPeeringConnections[i].VpcPeeringConnectionId) < aws.ToString(report.VPCPeeringConnections[j].VpcPeeringConnectionId)
	})
	sort.Slice(report.TransitGatewayVPCs, func(i, j int) bool {
		return aws.ToString(report.TransitGatewayVPCs[i].TransitGatewayAttachmentId) < aws.ToString(report.TransitGatewayVPCs[j].TransitGatewayAttachmentId)
	})
	sort.Slice(report.VPNGateways, func(i, j int) bool {
		return aws.ToString(report.VPNGateways[i].VpnGatewayId) < aws.ToString(report.VPNGateways[j].VpnGatewayId)
	})
}
