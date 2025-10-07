// Package rules provides embedded rule definitions for aap-insight.
package rules

import _ "embed"

// DefaultRulesContent contains the embedded YAML rules file.
// This is loaded at compile time from baseline_troubleshooting_rules.yaml.
//
//go:embed baseline_troubleshooting_rules.yaml
var DefaultRulesContent []byte
