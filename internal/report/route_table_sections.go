package report

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func printRouteTablesSection(tables []types.RouteTable, subnets []types.Subnet, colors Colorizer) {
	section(fmt.Sprintf("Route Tables (%d)", len(tables)), colors)
	if len(tables) == 0 {
		empty()
		return
	}
	subnetNames := subnetNamesByID(subnets)
	for i, table := range tables {
		if i > 0 {
			resourceGap()
		}
		name := tagValue(table.Tags, "Name")
		resourceHeader(aws.ToString(table.RouteTableId), colors)
		printResourceRows([][]string{
			{"Name", nameOrDash(name)},
			{"Main", fmt.Sprint(isMainRouteTable(table))},
		})
		subsection("Associations", colors)
		printIndentedTable([]string{"Scope", "Association ID", "Subnet", "Subnet Name", "State"}, routeTableAssociationRows(table, subnetNames, colors))
		subsection("Routes", colors)
		printIndentedTable([]string{"Dest Type", "Destination", "Target Type", "Target", "State", "Origin"}, routeRows(table.Routes, colors))
	}
	fmt.Println()
}

// isMainRouteTable reports whether table is the VPC's main (implicit)
// route table.
func isMainRouteTable(table types.RouteTable) bool {
	for _, association := range table.Associations {
		if aws.ToBool(association.Main) {
			return true
		}
	}
	return false
}

func routeTableAssociationRows(table types.RouteTable, subnetNames map[string]string, colors Colorizer) [][]string {
	rows := make([][]string, 0, len(table.Associations))
	for _, association := range table.Associations {
		subnetID := aws.ToString(association.SubnetId)
		rows = append(rows, []string{
			routeTableAssociationScope(association),
			aws.ToString(association.RouteTableAssociationId),
			subnetID,
			nameOrDash(subnetNames[subnetID]),
			colors.status(routeTableAssociationStateName(association.AssociationState)),
		})
	}
	return rows
}

// routeTableAssociationStateName reports "-" for the rare case AWS omits
// AssociationState (e.g. very old associations predating the field) instead
// of panicking on a nil dereference.
func routeTableAssociationStateName(state *types.RouteTableAssociationState) string {
	if state == nil {
		return "-"
	}
	return string(state.State)
}

func routeTableAssociationScope(association types.RouteTableAssociation) string {
	if aws.ToBool(association.Main) {
		return "main"
	}
	return "subnet"
}

func routeRows(routes []types.Route, colors Colorizer) [][]string {
	rows := make([][]string, 0, len(routes))
	for _, route := range routes {
		rows = append(rows, []string{
			routeDestinationType(route),
			routeDestination(route),
			routeTargetType(route),
			routeTarget(route),
			colors.status(string(route.State)),
			string(route.Origin),
		})
	}
	return rows
}
