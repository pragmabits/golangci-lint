//golangcitest:args -Edefcheck
//golangcitest:config_path testdata/defcheck_rules.yml
package testdata

/*
 #include <stdio.h>
 #include <stdlib.h>

 void myprint(char* s) {
 	printf("%d\n", s);
 }
*/
import "C"

import (
	"strings"
	"unsafe"
)

func _() {
	cs := C.CString("Hello from stdio\n")
	C.myprint(cs)
	C.free(unsafe.Pointer(cs))
}

func JoinWithCgo(parts []string) string {
	var buf strings.Builder // want `declaration name "buf" is forbidden by pattern "\^\(cfg\|buf\)\$" for local-var`
	for _, part := range parts {
		buf.WriteString(part)
	}

	return buf.String()
}
