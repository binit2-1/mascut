package main

import "fmt"

// version is set by scripts/dist/build.sh.
var version = "dev"

func init() {
	register("version", "print the version", func([]string) error {
		fmt.Println("mascut", version)
		return nil
	})
}
