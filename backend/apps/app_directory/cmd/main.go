package main

import "os"

func main() {
	if err := RootApp.Execute(); err != nil {
		os.Exit(1)
	}
}
