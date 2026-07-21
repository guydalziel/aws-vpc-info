package report

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestTagValue(t *testing.T) {
	tags := []types.Tag{
		{Key: aws.String("Name"), Value: aws.String("prod-vpc")},
		{Key: aws.String("env"), Value: aws.String("prod")},
	}
	if got := tagValue(tags, "Name"); got != "prod-vpc" {
		t.Errorf("tagValue(Name) = %q, want %q", got, "prod-vpc")
	}
	if got := tagValue(tags, "missing"); got != "" {
		t.Errorf("tagValue(missing) = %q, want empty", got)
	}
}

func TestNameOrDash(t *testing.T) {
	if got := nameOrDash(""); got != "-" {
		t.Errorf("nameOrDash(\"\") = %q, want %q", got, "-")
	}
	if got := nameOrDash("web"); got != "web" {
		t.Errorf("nameOrDash(web) = %q, want %q", got, "web")
	}
}

func TestJoinIPv6CIDRs(t *testing.T) {
	associations := []types.VpcIpv6CidrBlockAssociation{
		{Ipv6CidrBlock: aws.String("2001:db8::/56")},
		{Ipv6CidrBlock: aws.String("2001:db9::/56")},
	}
	if got, want := joinIPv6CIDRs(associations), "2001:db8::/56, 2001:db9::/56"; got != want {
		t.Errorf("joinIPv6CIDRs() = %q, want %q", got, want)
	}
	if got := joinIPv6CIDRs(nil); got != "" {
		t.Errorf("joinIPv6CIDRs(nil) = %q, want empty", got)
	}
}

func TestRouteDestination(t *testing.T) {
	tests := []struct {
		name  string
		route types.Route
		want  string
	}{
		{"ipv4", types.Route{DestinationCidrBlock: aws.String("10.0.0.0/16")}, "10.0.0.0/16"},
		{"ipv6", types.Route{DestinationIpv6CidrBlock: aws.String("::/0")}, "::/0"},
		{"prefix list", types.Route{DestinationPrefixListId: aws.String("pl-123")}, "pl-123"},
		{"none", types.Route{}, "-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routeDestination(tt.route); got != tt.want {
				t.Errorf("routeDestination() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRouteDestinationType(t *testing.T) {
	tests := []struct {
		name  string
		route types.Route
		want  string
	}{
		{"ipv4", types.Route{DestinationCidrBlock: aws.String("10.0.0.0/16")}, "IPv4 CIDR"},
		{"ipv6", types.Route{DestinationIpv6CidrBlock: aws.String("::/0")}, "IPv6 CIDR"},
		{"prefix list", types.Route{DestinationPrefixListId: aws.String("pl-123")}, "prefix list"},
		{"none", types.Route{}, "-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routeDestinationType(tt.route); got != tt.want {
				t.Errorf("routeDestinationType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRouteTargetType(t *testing.T) {
	tests := []struct {
		name  string
		route types.Route
		want  string
	}{
		{"local", types.Route{GatewayId: aws.String("local")}, "local"},
		{"igw", types.Route{GatewayId: aws.String("igw-123")}, "internet gateway"},
		{"vgw", types.Route{GatewayId: aws.String("vgw-123")}, "virtual private gateway"},
		{"other gateway", types.Route{GatewayId: aws.String("foo-123")}, "gateway"},
		{"nat", types.Route{NatGatewayId: aws.String("nat-123")}, "NAT gateway"},
		{"tgw", types.Route{TransitGatewayId: aws.String("tgw-123")}, "transit gateway"},
		{"peering", types.Route{VpcPeeringConnectionId: aws.String("pcx-123")}, "VPC peering"},
		{"eni", types.Route{NetworkInterfaceId: aws.String("eni-123")}, "network interface"},
		{"eigw", types.Route{EgressOnlyInternetGatewayId: aws.String("eigw-123")}, "egress-only IGW"},
		{"instance", types.Route{InstanceId: aws.String("i-123")}, "instance"},
		{"local gateway", types.Route{LocalGatewayId: aws.String("lgw-123")}, "local gateway"},
		{"carrier", types.Route{CarrierGatewayId: aws.String("cagw-123")}, "carrier gateway"},
		{"core network", types.Route{CoreNetworkArn: aws.String("arn:aws:networkmanager::123:core-network/cn-1")}, "core network"},
		{"none", types.Route{}, "-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routeTargetType(tt.route); got != tt.want {
				t.Errorf("routeTargetType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPortRange(t *testing.T) {
	if got, want := portRange(nil), "all"; got != want {
		t.Errorf("portRange(nil) = %q, want %q", got, want)
	}
	single := &types.PortRange{From: aws.Int32(443), To: aws.Int32(443)}
	if got, want := portRange(single), "443"; got != want {
		t.Errorf("portRange(single) = %q, want %q", got, want)
	}
	rangeVal := &types.PortRange{From: aws.Int32(8000), To: aws.Int32(8080)}
	if got, want := portRange(rangeVal), "8000-8080"; got != want {
		t.Errorf("portRange(range) = %q, want %q", got, want)
	}
}

func TestIcmpTypeCode(t *testing.T) {
	if got, want := icmpTypeCode(nil), "-"; got != want {
		t.Errorf("icmpTypeCode(nil) = %q, want %q", got, want)
	}
	all := &types.IcmpTypeCode{Type: aws.Int32(-1), Code: aws.Int32(-1)}
	if got, want := icmpTypeCode(all), "all"; got != want {
		t.Errorf("icmpTypeCode(all) = %q, want %q", got, want)
	}
	specific := &types.IcmpTypeCode{Type: aws.Int32(8), Code: aws.Int32(0)}
	if got, want := icmpTypeCode(specific), "type=8 code=0"; got != want {
		t.Errorf("icmpTypeCode(specific) = %q, want %q", got, want)
	}
}

func TestProtocol(t *testing.T) {
	if got, want := protocol(nil), "-"; got != want {
		t.Errorf("protocol(nil) = %q, want %q", got, want)
	}
	if got, want := protocol(aws.String("-1")), "all"; got != want {
		t.Errorf("protocol(-1) = %q, want %q", got, want)
	}
	if got, want := protocol(aws.String("tcp")), "tcp"; got != want {
		t.Errorf("protocol(tcp) = %q, want %q", got, want)
	}
}

func TestFormatDHCPOptions(t *testing.T) {
	configs := []types.DhcpConfiguration{
		{
			Key: aws.String("domain-name-servers"),
			Values: []types.AttributeValue{
				{Value: aws.String("AmazonProvidedDNS")},
			},
		},
		{
			Key: aws.String("domain-name"),
			Values: []types.AttributeValue{
				{Value: aws.String("ec2.internal")},
				{Value: aws.String("example.com")},
			},
		},
	}
	got := formatDHCPOptions(configs)
	want := "domain-name-servers=AmazonProvidedDNS domain-name=ec2.internal,example.com"
	if got != want {
		t.Errorf("formatDHCPOptions() = %q, want %q", got, want)
	}
}

func TestSortedKeys(t *testing.T) {
	values := map[string]string{"b": "2", "a": "1", "c": "3"}
	got := sortedKeys(values)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("sortedKeys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sortedKeys()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
