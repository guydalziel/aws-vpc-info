package report

import (
	"fmt"
	"strings"
)

// SectionSet is which report sections to print, as returned by
// ParseSectionSelection and consumed by PrintReport.
type SectionSet map[string]bool

// Has reports whether section id is selected.
func (s SectionSet) Has(id string) bool {
	return s[id]
}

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

// ParseSectionSelection parses a comma-separated -sections flag value (see
// AllSectionNames for the full list, plus "all" and "default"). An empty
// value selects the default sections.
func ParseSectionSelection(value string) (SectionSet, error) {
	selected := make(SectionSet)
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

// AllSectionNames returns every section name accepted by -sections, for use
// in flag help text.
func AllSectionNames() []string {
	return allSectionIDs
}

func normalizeSectionName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	value = strings.ReplaceAll(value, " ", "-")
	return value
}

func addSections(selected SectionSet, ids []string) {
	for _, id := range ids {
		selected[id] = true
	}
}
