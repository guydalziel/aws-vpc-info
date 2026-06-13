package main

import (
	"fmt"
	"strings"
)

type sectionSet map[string]bool

var defaultSectionIDs = []string{
	"overview",
	"subnet-layers",
	"route-tables",
	"gateways",
	"endpoints",
	"network-acls",
	"network-interfaces",
	"instances",
	"connectivity",
}

var allSectionIDs = []string{
	"overview",
	"tags",
	"dhcp-options",
	"subnet-layers",
	"subnets",
	"route-tables",
	"gateways",
	"endpoints",
	"network-acls",
	"security-groups",
	"network-interfaces",
	"instances",
	"connectivity",
	"flow-logs",
}

var sectionAliases = map[string]string{
	"overview":           "overview",
	"summary":            "overview",
	"tags":               "tags",
	"vpc-tags":           "tags",
	"dhcp-options":       "dhcp-options",
	"dhcp":               "dhcp-options",
	"dhcp-option-sets":   "dhcp-options",
	"subnet-layers":      "subnet-layers",
	"layers":             "subnet-layers",
	"subnets":            "subnets",
	"route-tables":       "route-tables",
	"routes":             "route-tables",
	"gateways":           "gateways",
	"endpoints":          "endpoints",
	"vpc-endpoints":      "endpoints",
	"network-acls":       "network-acls",
	"acls":               "network-acls",
	"nacls":              "network-acls",
	"security-groups":    "security-groups",
	"sgs":                "security-groups",
	"network-interfaces": "network-interfaces",
	"enis":               "network-interfaces",
	"instances":          "instances",
	"ec2":                "instances",
	"connectivity":       "connectivity",
	"vpc-connectivity":   "connectivity",
	"flow-logs":          "flow-logs",
}

func parseSectionSelection(value string) (sectionSet, error) {
	selected := make(sectionSet)
	if strings.TrimSpace(value) == "" {
		addSections(selected, defaultSectionIDs)
		return selected, nil
	}

	for _, raw := range strings.Split(value, ",") {
		name := normalizeSectionName(raw)
		if name == "" {
			continue
		}
		switch name {
		case "all":
			addSections(selected, allSectionIDs)
			continue
		case "default":
			addSections(selected, defaultSectionIDs)
			continue
		}
		id, ok := sectionAliases[name]
		if !ok {
			return nil, fmt.Errorf("unknown section %q; available sections: %s", strings.TrimSpace(raw), strings.Join(allSectionIDs, ", "))
		}
		selected[id] = true
	}

	if len(selected) == 0 {
		addSections(selected, defaultSectionIDs)
	}
	return selected, nil
}

func normalizeSectionName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	value = strings.ReplaceAll(value, " ", "-")
	return value
}

func addSections(selected sectionSet, ids []string) {
	for _, id := range ids {
		selected[id] = true
	}
}

func (s sectionSet) has(id string) bool {
	return s[id]
}
