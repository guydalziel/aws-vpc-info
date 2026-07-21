package report

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestExplicitLayer(t *testing.T) {
	tests := []struct {
		name string
		tags []types.Tag
		want string
	}{
		{"layer tag", []types.Tag{{Key: aws.String("Layer"), Value: aws.String("Public")}}, "public"},
		{"tier tag", []types.Tag{{Key: aws.String("tier"), Value: aws.String("db")}}, "database"},
		{"name token", []types.Tag{{Key: aws.String("Name"), Value: aws.String("prod-private-app-1a")}}, "private"},
		{"no signal", []types.Tag{{Key: aws.String("Name"), Value: aws.String("prod-1a")}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subnet := types.Subnet{Tags: tt.tags}
			if got := explicitLayer(subnet); got != tt.want {
				t.Errorf("explicitLayer() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInferredLayer(t *testing.T) {
	tests := []struct {
		name  string
		table types.RouteTable
		want  string
	}{
		{
			name: "igw default route",
			table: types.RouteTable{Routes: []types.Route{
				{DestinationCidrBlock: aws.String("0.0.0.0/0"), GatewayId: aws.String("igw-123")},
			}},
			want: "public",
		},
		{
			name: "nat default route",
			table: types.RouteTable{Routes: []types.Route{
				{DestinationCidrBlock: aws.String("0.0.0.0/0"), NatGatewayId: aws.String("nat-123")},
			}},
			want: "private",
		},
		{
			name: "no default route",
			table: types.RouteTable{Routes: []types.Route{
				{DestinationCidrBlock: aws.String("10.0.0.0/16"), GatewayId: aws.String("local")},
			}},
			want: "isolated",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inferredLayer(tt.table); got != tt.want {
				t.Errorf("inferredLayer() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSubnet24Assignment(t *testing.T) {
	key1, cidr1 := subnet24Assignment("10.0.1.37/24")
	if want := "10.0.1.0/24"; cidr1 != want {
		t.Errorf("subnet24Assignment cidr = %q, want %q", cidr1, want)
	}
	key2, _ := subnet24Assignment("10.0.2.0/24")
	if key1 >= key2 {
		t.Errorf("expected 10.0.1.0/24 (key=%d) to sort before 10.0.2.0/24 (key=%d)", key1, key2)
	}

	if _, cidr := subnet24Assignment("not-a-cidr"); cidr != "-" {
		t.Errorf("subnet24Assignment(invalid) cidr = %q, want %q", cidr, "-")
	}
}

func TestBuildSubnetLayersGroupsByName(t *testing.T) {
	subnets := []types.Subnet{
		{
			SubnetId:  aws.String("subnet-public"),
			CidrBlock: aws.String("10.0.1.0/24"),
			Tags:      []types.Tag{{Key: aws.String("Name"), Value: aws.String("public-1a")}},
		},
		{
			SubnetId:  aws.String("subnet-private"),
			CidrBlock: aws.String("10.0.2.0/24"),
			Tags:      []types.Tag{{Key: aws.String("Name"), Value: aws.String("private-1a")}},
		},
	}
	routeTables := []types.RouteTable{
		{
			RouteTableId: aws.String("rtb-public"),
			Associations: []types.RouteTableAssociation{{SubnetId: aws.String("subnet-public")}},
			Routes:       []types.Route{{DestinationCidrBlock: aws.String("0.0.0.0/0"), GatewayId: aws.String("igw-1")}},
		},
		{
			RouteTableId: aws.String("rtb-private"),
			Associations: []types.RouteTableAssociation{{SubnetId: aws.String("subnet-private")}},
			Routes:       []types.Route{{DestinationCidrBlock: aws.String("0.0.0.0/0"), NatGatewayId: aws.String("nat-1")}},
		},
	}

	layers := buildSubnetLayers(subnets, routeTables)
	if len(layers) != 2 {
		t.Fatalf("len(layers) = %d, want 2", len(layers))
	}

	groups := layersByName(layers)
	names := make([]string, len(groups))
	for i, group := range groups {
		names[i] = group.Name
	}
	want := []string{"public", "private"}
	if len(names) != len(want) || names[0] != want[0] || names[1] != want[1] {
		t.Errorf("layer group names = %v, want %v", names, want)
	}
}
