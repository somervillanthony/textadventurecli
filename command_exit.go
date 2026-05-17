package main

import (
	"fmt"
	"os"
)

func commandExit(args []string) error {
	fmt.Println("Exiting Text Adventure...")
	os.Exit(0)
	return nil
}
