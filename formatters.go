package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func tagValue(tags []types.Tag, key string) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == key {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}

func subnetNamesByID(subnets []types.Subnet) map[string]string {
	names := make(map[string]string, len(subnets))
	for _, subnet := range subnets {
		names[aws.ToString(subnet.SubnetId)] = tagValue(subnet.Tags, "Name")
	}
	return names
}

func nameSuffix(name string) string {
	if name == "" {
		return ""
	}
	return "(" + name + ")"
}

func nameOrDash(name string) string {
	if name == "" {
		return "-"
	}
	return name
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func joinIPv6CIDRs(associations []types.VpcIpv6CidrBlockAssociation) string {
	values := make([]string, 0, len(associations))
	for _, association := range associations {
		values = append(values, aws.ToString(association.Ipv6CidrBlock))
	}
	return strings.Join(values, ", ")
}

func joinSubnetIPv6CIDRs(associations []types.SubnetIpv6CidrBlockAssociation) string {
	values := make([]string, 0, len(associations))
	for _, association := range associations {
		values = append(values, aws.ToString(association.Ipv6CidrBlock))
	}
	return strings.Join(values, ", ")
}

func formatDHCPOptions(configs []types.DhcpConfiguration) string {
	parts := make([]string, 0, len(configs))
	for _, config := range configs {
		values := make([]string, 0, len(config.Values))
		for _, value := range config.Values {
			values = append(values, aws.ToString(value.Value))
		}
		parts = append(parts, fmt.Sprintf("%s=%s", aws.ToString(config.Key), strings.Join(values, ",")))
	}
	return strings.Join(parts, " ")
}

func routeDestination(route types.Route) string {
	for _, value := range []string{
		aws.ToString(route.DestinationCidrBlock),
		aws.ToString(route.DestinationIpv6CidrBlock),
		aws.ToString(route.DestinationPrefixListId),
	} {
		if value != "" {
			return value
		}
	}
	return "-"
}

func routeDestinationType(route types.Route) string {
	switch {
	case route.DestinationCidrBlock != nil:
		return "IPv4 CIDR"
	case route.DestinationIpv6CidrBlock != nil:
		return "IPv6 CIDR"
	case route.DestinationPrefixListId != nil:
		return "prefix list"
	default:
		return "-"
	}
}

func routeTarget(route types.Route) string {
	targets := []string{
		aws.ToString(route.GatewayId),
		aws.ToString(route.NatGatewayId),
		aws.ToString(route.TransitGatewayId),
		aws.ToString(route.VpcPeeringConnectionId),
		aws.ToString(route.NetworkInterfaceId),
		aws.ToString(route.EgressOnlyInternetGatewayId),
		aws.ToString(route.InstanceId),
		aws.ToString(route.LocalGatewayId),
		aws.ToString(route.CarrierGatewayId),
		aws.ToString(route.CoreNetworkArn),
	}
	for _, target := range targets {
		if target != "" {
			return target
		}
	}
	return "-"
}

func routeTargetType(route types.Route) string {
	switch {
	case route.GatewayId != nil:
		target := aws.ToString(route.GatewayId)
		if target == "local" {
			return "local"
		}
		if strings.HasPrefix(target, "igw-") {
			return "internet gateway"
		}
		if strings.HasPrefix(target, "vgw-") {
			return "virtual private gateway"
		}
		return "gateway"
	case route.NatGatewayId != nil:
		return "NAT gateway"
	case route.TransitGatewayId != nil:
		return "transit gateway"
	case route.VpcPeeringConnectionId != nil:
		return "VPC peering"
	case route.NetworkInterfaceId != nil:
		return "network interface"
	case route.EgressOnlyInternetGatewayId != nil:
		return "egress-only IGW"
	case route.InstanceId != nil:
		return "instance"
	case route.LocalGatewayId != nil:
		return "local gateway"
	case route.CarrierGatewayId != nil:
		return "carrier gateway"
	case route.CoreNetworkArn != nil:
		return "core network"
	default:
		return "-"
	}
}

func attachmentStates(attachments []types.InternetGatewayAttachment, colors colorizer) string {
	values := make([]string, 0, len(attachments))
	for _, attachment := range attachments {
		values = append(values, fmt.Sprintf("vpc=%s %s", aws.ToString(attachment.VpcId), colors.status(string(attachment.State))))
	}
	return strings.Join(values, ", ")
}

func egressOnlyAttachments(attachments []types.InternetGatewayAttachment, colors colorizer) string {
	return attachmentStates(attachments, colors)
}

func natAddresses(addresses []types.NatGatewayAddress) string {
	values := make([]string, 0, len(addresses))
	for _, address := range addresses {
		values = append(values, fmt.Sprintf("%s/%s", aws.ToString(address.PrivateIp), aws.ToString(address.PublicIp)))
	}
	return strings.Join(values, ", ")
}

func vpnAttachments(attachments []types.VpcAttachment, colors colorizer) string {
	values := make([]string, 0, len(attachments))
	for _, attachment := range attachments {
		values = append(values, fmt.Sprintf("vpc=%s %s", aws.ToString(attachment.VpcId), colors.status(string(attachment.State))))
	}
	return strings.Join(values, ", ")
}

func endpointSecurityGroups(groups []types.SecurityGroupIdentifier) string {
	values := make([]string, 0, len(groups))
	for _, group := range groups {
		values = append(values, aws.ToString(group.GroupId))
	}
	return strings.Join(values, ", ")
}

func aclCIDR(entry types.NetworkAclEntry) string {
	if entry.CidrBlock != nil {
		return aws.ToString(entry.CidrBlock)
	}
	if entry.Ipv6CidrBlock != nil {
		return aws.ToString(entry.Ipv6CidrBlock)
	}
	return "-"
}

func protocol(protocol *string) string {
	if protocol == nil {
		return "-"
	}
	value := aws.ToString(protocol)
	if value == "-1" {
		return "all"
	}
	return value
}

func portRange(portRange *types.PortRange) string {
	if portRange == nil {
		return "all"
	}
	from := aws.ToInt32(portRange.From)
	to := aws.ToInt32(portRange.To)
	if from == to {
		return fmt.Sprint(from)
	}
	return fmt.Sprintf("%d-%d", from, to)
}

func icmpTypeCode(icmp *types.IcmpTypeCode) string {
	if icmp == nil {
		return "-"
	}
	typeValue := aws.ToInt32(icmp.Type)
	codeValue := aws.ToInt32(icmp.Code)
	if typeValue == -1 && codeValue == -1 {
		return "all"
	}
	return fmt.Sprintf("type=%d code=%d", typeValue, codeValue)
}

func publicIP(association *types.NetworkInterfaceAssociation) string {
	if association == nil {
		return "-"
	}
	if association.PublicIp != nil {
		return aws.ToString(association.PublicIp)
	}
	return aws.ToString(association.PublicDnsName)
}

func eniAttachment(attachment *types.NetworkInterfaceAttachment) string {
	if attachment == nil {
		return "-"
	}
	return fmt.Sprintf("%s %s", aws.ToString(attachment.AttachmentId), string(attachment.Status))
}

func eniGroups(groups []types.GroupIdentifier) string {
	values := make([]string, 0, len(groups))
	for _, group := range groups {
		values = append(values, aws.ToString(group.GroupId))
	}
	return strings.Join(values, ", ")
}

func flowLogDestination(flowLog types.FlowLog) string {
	if flowLog.LogDestination != nil {
		return aws.ToString(flowLog.LogDestination)
	}
	return aws.ToString(flowLog.LogGroupName)
}
