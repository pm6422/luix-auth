package service

import (
	"testing"

	"github.com/pm6422/luix-passport/internal/db"
)

func TestMatchAccessRules(t *testing.T) {
	rules := []db.ApplicationAccessRule{
		{RuleType: AccessRuleUser, TargetID: "u-allowed"},
		{RuleType: AccessRuleUserRole, TargetID: "r-admin"},
	}

	cases := []struct {
		name     string
		enabled  bool
		rules    []db.ApplicationAccessRule
		userID   string
		roleIDs  []string
		expected bool
	}{
		{"disabled allows everyone", false, nil, "u-anyone", nil, true},
		{"enabled with empty rules fails closed", true, nil, "u-anyone", []string{"r-admin"}, false},
		{"exact user match allowed", true, rules, "u-allowed", nil, true},
		{"user role match allowed", true, rules, "u-other", []string{"r-admin"}, true},
		{"no match denied", true, rules, "u-other", []string{"r-viewer"}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := MatchAccessRules(tc.enabled, tc.rules, tc.userID, tc.roleIDs); got != tc.expected {
				t.Fatalf("got %v, want %v", got, tc.expected)
			}
		})
	}
}
