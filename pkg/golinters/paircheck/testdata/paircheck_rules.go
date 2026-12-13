//golangcitest:args -Epaircheck
//golangcitest:config_path testdata/paircheck_rules.yml
package testdata

import (
	"os"
	"sync"
)

func Leaked(path string) error {
	file, err := os.Open(path) // want "\\[file\\] Open requires Close on file before function exit"
	if err != nil {
		return err
	}

	_, err = file.Stat()

	return err
}

func Closed(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Stat()

	return err
}

// Returned hands the obligation to its caller: the rule transfers it on return.
func Returned(path string) (*os.File, error) {
	return os.Open(path)
}

func Locked(mutex *sync.Mutex, counter *int) {
	mutex.Lock() // want "\\[lock\\] Lock requires Unlock on mutex before function exit"
	*counter++
}

func Unlocked(mutex *sync.Mutex, counter *int) {
	mutex.Lock()
	defer mutex.Unlock()
	*counter++
}
