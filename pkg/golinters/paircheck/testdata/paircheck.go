//golangcitest:args -Epaircheck
//golangcitest:expected_exitcode 0
package testdata

import (
	"os"
	"sync"
)

// Without rules, nothing is reported.

func OpenWithoutRules(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}

	_, err = file.Stat()

	return err
}

func LockWithoutRules(mutex *sync.Mutex, counter *int) {
	mutex.Lock()
	*counter++
}
