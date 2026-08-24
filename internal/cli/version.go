package cli

import "fmt"

func runVersion() error {
	fmt.Println("kitsune " + version)
	return nil
}
