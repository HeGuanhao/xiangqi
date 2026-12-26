//go:build !windows

package main

import "log"

func browserOpened()          {}
func prepareConsole()         {}
func reportFailure(err error) { log.Print(err) }
