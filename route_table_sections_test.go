package main

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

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
