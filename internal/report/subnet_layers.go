package report

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type subnetLayer struct {
	Name       string
	Subnet     types.Subnet
	RouteTable types.RouteTable
	SortKey    uint32
	SortCIDR   string
}

type subnetLayerGroup struct {
	Name    string
	Subnets []subnetLayer
}

func buildSubnetLayers(subnets []types.Subnet, routeTables []types.RouteTable) []subnetLayer {
	mainRouteTable := findMainRouteTable(routeTables)
	routeTablesBySubnet := routeTablesBySubnetID(routeTables)
	layers := make([]subnetLayer, 0, len(subnets))

	for _, subnet := range subnets {
		routeTable, ok := routeTablesBySubnet[aws.ToString(subnet.SubnetId)]
		if !ok {
			routeTable = mainRouteTable
		}

		name := explicitLayer(subnet)
		if name == "" {
			name = inferredLayer(routeTable)
		}
		sortKey, sortCIDR := subnet24Assignment(aws.ToString(subnet.CidrBlock))
		layers = append(layers, subnetLayer{
			Name:       name,
			Subnet:     subnet,
			RouteTable: routeTable,
			SortKey:    sortKey,
			SortCIDR:   sortCIDR,
		})
	}

	sort.SliceStable(layers, func(i, j int) bool {
		if layers[i].SortKey != layers[j].SortKey {
			return layers[i].SortKey < layers[j].SortKey
		}
		if layers[i].Name != layers[j].Name {
			return layers[i].Name < layers[j].Name
		}
		return aws.ToString(layers[i].Subnet.SubnetId) < aws.ToString(layers[j].Subnet.SubnetId)
	})
	return layers
}

func layersByName(layers []subnetLayer) []subnetLayerGroup {
	groups := make([]subnetLayerGroup, 0)
	indexByName := make(map[string]int)
	for _, layer := range layers {
		index, ok := indexByName[layer.Name]
		if !ok {
			index = len(groups)
			indexByName[layer.Name] = index
			groups = append(groups, subnetLayerGroup{Name: layer.Name})
		}
		groups[index].Subnets = append(groups[index].Subnets, layer)
	}
	return groups
}

func routeTablesBySubnetID(routeTables []types.RouteTable) map[string]types.RouteTable {
	bySubnet := make(map[string]types.RouteTable)
	for _, table := range routeTables {
		for _, association := range table.Associations {
			subnetID := aws.ToString(association.SubnetId)
			if subnetID != "" {
				bySubnet[subnetID] = table
			}
		}
	}
	return bySubnet
}

func findMainRouteTable(routeTables []types.RouteTable) types.RouteTable {
	for _, table := range routeTables {
		if isMainRouteTable(table) {
			return table
		}
	}
	if len(routeTables) > 0 {
		return routeTables[0]
	}
	return types.RouteTable{}
}

func explicitLayer(subnet types.Subnet) string {
	for _, key := range []string{"Layer", "layer", "Tier", "tier", "SubnetLayer", "subnet-layer", "SubnetType", "subnet-type"} {
		if value := tagValue(subnet.Tags, key); value != "" {
			return normalizeLayerName(value)
		}
	}

	name := strings.ToLower(tagValue(subnet.Tags, "Name"))
	knownLayers := []string{"public", "private", "database", "data", "db", "isolated", "intra", "internal", "app", "application", "web", "management", "mgmt", "inspection", "firewall", "egress", "ingress"}
	for _, known := range knownLayers {
		if containsNameToken(name, known) {
			return normalizeLayerName(known)
		}
	}
	return ""
}

func inferredLayer(routeTable types.RouteTable) string {
	for _, route := range routeTable.Routes {
		if !isDefaultRoute(route) {
			continue
		}
		target := routeTarget(route)
		switch {
		case strings.HasPrefix(target, "igw-"):
			return "public"
		case strings.HasPrefix(target, "nat-"):
			return "private"
		case strings.HasPrefix(target, "tgw-"):
			return "private"
		case strings.HasPrefix(target, "vgw-"):
			return "private"
		case strings.HasPrefix(target, "eigw-"):
			return "private-ipv6"
		}
	}
	return "isolated"
}

func normalizeLayerName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "db", "data":
		return "database"
	case "app":
		return "application"
	case "mgmt":
		return "management"
	case "internal", "intra":
		return "isolated"
	default:
		return value
	}
}

func containsNameToken(name string, token string) bool {
	if name == "" {
		return false
	}
	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '-' || r == '_' || r == '/' || r == ':' || r == '.' || r == ' '
	})
	for _, part := range parts {
		if part == token {
			return true
		}
	}
	return false
}

func subnet24Assignment(cidr string) (uint32, string) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil || !prefix.Addr().Is4() {
		return ^uint32(0), "-"
	}
	addr := prefix.Masked().Addr().As4()
	value := uint32(addr[0])<<24 | uint32(addr[1])<<16 | uint32(addr[2])<<8 | uint32(addr[3])
	value &= 0xffffff00
	return value >> 8, fmt.Sprintf("%d.%d.%d.0/24", byte(value>>24), byte(value>>16), byte(value>>8))
}

func isDefaultRoute(route types.Route) bool {
	return aws.ToString(route.DestinationCidrBlock) == "0.0.0.0/0" ||
		aws.ToString(route.DestinationIpv6CidrBlock) == "::/0"
}

func layerRouteSummary(routeTable types.RouteTable) string {
	for _, route := range routeTable.Routes {
		if isDefaultRoute(route) {
			return fmt.Sprintf("%s -> %s", routeDestination(route), routeTarget(route))
		}
	}
	return "-"
}
