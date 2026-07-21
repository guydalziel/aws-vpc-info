package report

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func printNetworkACLsSection(acls []types.NetworkAcl, subnets []types.Subnet, colors Colorizer) {
	section(fmt.Sprintf("Network ACLs (%d)", len(acls)), colors)
	if len(acls) == 0 {
		empty()
		return
	}
	subnetNames := subnetNamesByID(subnets)
	for i, acl := range acls {
		if i > 0 {
			resourceGap()
		}
		name := tagValue(acl.Tags, "Name")
		resourceHeader(aws.ToString(acl.NetworkAclId), colors)
		printResourceRows([][]string{
			{"Name", nameOrDash(name)},
			{"Default", fmt.Sprint(aws.ToBool(acl.IsDefault))},
		})
		subsection("Subnet Associations", colors)
		printIndentedTable([]string{"Association ID", "Subnet", "Subnet Name"}, aclAssociationRows(acl.Associations, subnetNames))
		subsection("Rules", colors)
		printIndentedTable([]string{"Direction", "Rule #", "Action", "CIDR", "Protocol", "Ports", "ICMP"}, aclEntryRows(acl.Entries, colors))
	}
	fmt.Println()
}

func aclAssociationRows(associations []types.NetworkAclAssociation, subnetNames map[string]string) [][]string {
	rows := make([][]string, 0, len(associations))
	for _, association := range associations {
		subnetID := aws.ToString(association.SubnetId)
		rows = append(rows, []string{
			aws.ToString(association.NetworkAclAssociationId),
			subnetID,
			nameOrDash(subnetNames[subnetID]),
		})
	}
	return rows
}

func aclEntryRows(entries []types.NetworkAclEntry, colors Colorizer) [][]string {
	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, []string{
			aclEntryDirection(entry),
			fmt.Sprint(aws.ToInt32(entry.RuleNumber)),
			colors.status(string(entry.RuleAction)),
			aclCIDR(entry),
			protocol(entry.Protocol),
			portRange(entry.PortRange),
			icmpTypeCode(entry.IcmpTypeCode),
		})
	}
	return rows
}

func aclEntryDirection(entry types.NetworkAclEntry) string {
	if aws.ToBool(entry.Egress) {
		return "egress"
	}
	return "ingress"
}

func printSecurityGroupsSection(groups []types.SecurityGroup, colors Colorizer) {
	section(fmt.Sprintf("Security Groups (%d)", len(groups)), colors)
	if len(groups) == 0 {
		empty()
		return
	}
	for i, group := range groups {
		if i > 0 {
			resourceGap()
		}
		resourceHeader(aws.ToString(group.GroupId), colors)
		printResourceRows([][]string{
			{"Name", aws.ToString(group.GroupName)},
			{"Description", aws.ToString(group.Description)},
		})
		printSecurityGroupRules("Ingress Rules", "source", group.IpPermissions, colors)
		printSecurityGroupRules("Egress Rules", "destination", group.IpPermissionsEgress, colors)
	}
	fmt.Println()
}

func printSecurityGroupRules(title string, targetLabel string, permissions []types.IpPermission, colors Colorizer) {
	subsection(title, colors)
	if len(permissions) == 0 {
		return
	}
	rows := make([][]string, 0)
	for _, permission := range permissions {
		for _, target := range permissionTargets(permission) {
			rows = append(rows, []string{
				colors.status("allow"),
				protocol(permission.IpProtocol),
				permissionPorts(permission),
				target.Kind,
				target.Value,
				target.Description,
			})
		}
	}
	printIndentedTable([]string{"Action", "Protocol", "Ports", targetLabel + " Type", titleTargetHeader(targetLabel), "Description"}, rows)
}

func permissionPorts(permission types.IpPermission) string {
	if permission.FromPort == nil && permission.ToPort == nil {
		return "all"
	}
	from := aws.ToInt32(permission.FromPort)
	to := aws.ToInt32(permission.ToPort)
	if from == to {
		return fmt.Sprint(from)
	}
	return fmt.Sprintf("%d-%d", from, to)
}

type permissionTarget struct {
	Kind        string
	Value       string
	Description string
}

func permissionTargets(permission types.IpPermission) []permissionTarget {
	targets := make([]permissionTarget, 0)
	for _, cidr := range permission.IpRanges {
		targets = append(targets, permissionTarget{
			Kind:        "IPv4 CIDR",
			Value:       aws.ToString(cidr.CidrIp),
			Description: aws.ToString(cidr.Description),
		})
	}
	for _, cidr := range permission.Ipv6Ranges {
		targets = append(targets, permissionTarget{
			Kind:        "IPv6 CIDR",
			Value:       aws.ToString(cidr.CidrIpv6),
			Description: aws.ToString(cidr.Description),
		})
	}
	for _, group := range permission.UserIdGroupPairs {
		targets = append(targets, permissionTarget{
			Kind:        "security group",
			Value:       securityGroupTarget(group),
			Description: aws.ToString(group.Description),
		})
	}
	for _, prefixList := range permission.PrefixListIds {
		targets = append(targets, permissionTarget{
			Kind:        "prefix list",
			Value:       aws.ToString(prefixList.PrefixListId),
			Description: aws.ToString(prefixList.Description),
		})
	}
	if len(targets) == 0 {
		targets = append(targets, permissionTarget{Kind: "-", Value: "-", Description: "-"})
	}
	return targets
}

func titleTargetHeader(targetLabel string) string {
	if targetLabel == "source" {
		return "Source"
	}
	return "Destination"
}

func securityGroupTarget(group types.UserIdGroupPair) string {
	parts := []string{aws.ToString(group.GroupId)}
	if group.GroupName != nil {
		parts = append(parts, aws.ToString(group.GroupName))
	}
	if group.UserId != nil {
		parts = append(parts, "account="+aws.ToString(group.UserId))
	}
	if group.VpcId != nil {
		parts = append(parts, "vpc="+aws.ToString(group.VpcId))
	}
	return strings.Join(parts, " ")
}
