package main

import (
	"testing"
	"time"
)

func TestParseOptionsDefaults(t *testing.T) {
	t.Setenv("AWS_REGION", "")
	t.Setenv("AWS_PROFILE", "")

	opts, err := parseOptions([]string{"-region", "us-east-1"})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if got, want := opts.Region, "us-east-1"; got != want {
		t.Errorf("Region = %q, want %q", got, want)
	}
	if got, want := opts.Timeout, 2*time.Minute; got != want {
		t.Errorf("Timeout = %v, want %v", got, want)
	}
}

func TestParseOptionsEnvDefaults(t *testing.T) {
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_PROFILE", "my-profile")

	opts, err := parseOptions(nil)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if got, want := opts.Region, "eu-west-1"; got != want {
		t.Errorf("Region = %q, want %q", got, want)
	}
	if got, want := opts.Profile, "my-profile"; got != want {
		t.Errorf("Profile = %q, want %q", got, want)
	}
}

func TestParseOptionsInvalidFlag(t *testing.T) {
	if _, err := parseOptions([]string{"-bogus"}); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{"valid", Options{Region: "us-east-1", Timeout: time.Minute}, false},
		{"missing region", Options{Timeout: time.Minute}, true},
		{"zero timeout", Options{Region: "us-east-1"}, true},
		{"negative timeout", Options{Region: "us-east-1", Timeout: -1}, true},
		{"list-vpcs with vpc-id", Options{Region: "us-east-1", Timeout: time.Minute, ListVPCs: true, VPCID: "vpc-1"}, true},
		{"list-vpcs with name", Options{Region: "us-east-1", Timeout: time.Minute, ListVPCs: true, VPCName: "prod"}, true},
		{"vpc-id and name both set", Options{Region: "us-east-1", Timeout: time.Minute, VPCID: "vpc-1", VPCName: "prod"}, true},
		{"vpc-id only", Options{Region: "us-east-1", Timeout: time.Minute, VPCID: "vpc-1"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
