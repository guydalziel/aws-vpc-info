package report

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestIsMainRouteTable(t *testing.T) {
	main := types.RouteTable{Associations: []types.RouteTableAssociation{{Main: aws.Bool(true)}}}
	if !isMainRouteTable(main) {
		t.Error("expected main route table to be detected")
	}

	notMain := types.RouteTable{Associations: []types.RouteTableAssociation{{Main: aws.Bool(false), SubnetId: aws.String("subnet-1")}}}
	if isMainRouteTable(notMain) {
		t.Error("expected non-main route table to not be detected as main")
	}

	noAssociations := types.RouteTable{}
	if isMainRouteTable(noAssociations) {
		t.Error("expected route table with no associations to not be detected as main")
	}
}

func TestRouteTableAssociationStateName(t *testing.T) {
	tests := []struct {
		name  string
		state *types.RouteTableAssociationState
		want  string
	}{
		{"associated", &types.RouteTableAssociationState{State: types.RouteTableAssociationStateCodeAssociated}, "associated"},
		{"nil state (AWS omits it for very old associations)", nil, "-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := routeTableAssociationStateName(tt.state); got != tt.want {
				t.Errorf("routeTableAssociationStateName() = %q, want %q", got, tt.want)
			}
		})
	}
}
