//golangcitest:args -Edefcheck
//golangcitest:expected_exitcode 0
package testdata

import "strings"

// Without rules, nothing is reported.

func JoinWithoutRules(parts []string) string {
	var buf strings.Builder
	for _, part := range parts {
		buf.WriteString(part)
	}

	return buf.String()
}
