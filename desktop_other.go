//go:build !windows || !amd64

package main

import "xiangqi/internal/update"

func runDesktop(string, *update.Manager, func() bool) (bool, string) { return false, "" }
