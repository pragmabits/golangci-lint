//golangcitest:args -Edefcheck
//golangcitest:config_path testdata/defcheck_rules.yml
package testdata

import "strings"

type Builder struct {
	tmpName string
}

func (b *Builder) GetName() string { // want `declaration name "GetName" is forbidden: a getter is named after what it returns`
	return b.tmpName
}

// GetDefault is a function, which the getter rule leaves out.
func GetDefault() string {
	return ""
}

func Join(parts []string) string {
	var buf strings.Builder // want `declaration name "buf" is forbidden by pattern "\^\(cfg\|buf\)\$" for local-var`
	for _, part := range parts {
		buf.WriteString(part)
	}

	return buf.String()
}

func Repeat(count int) string {
	tmpText := "" // want `declaration name "tmpText" is forbidden by pattern "\^tmp" for local-var`

tmpLoop:
	for {
		if count == 0 {
			break tmpLoop
		}

		tmpText += "x"
		count--
	}

	return tmpText
}
