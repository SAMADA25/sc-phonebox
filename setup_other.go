//go:build !windows

package main

import "fmt"

func setup()           { fmt.Println("sc-phonebox serve | act <n> | demo | install") }
func logToFile()       {}
func drives() []string { return nil }
