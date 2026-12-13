//golangcitest:args -Epaircheck
//golangcitest:config_path testdata/paircheck_rules.yml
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
	"os"
	"unsafe"
)

func _() {
	cs := C.CString("Hello from stdio\n")
	C.myprint(cs)
	C.free(unsafe.Pointer(cs))
}

func LeakedWithCgo(path string) error {
	file, err := os.Open(path) // want "\\[file\\] Open requires Close on file before function exit"
	if err != nil {
		return err
	}

	_, err = file.Stat()

	return err
}

func ClosedWithCgo(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Stat()

	return err
}
