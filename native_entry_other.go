//go:build !windows

package main

// Non-Windows and CLI behavior are unchanged.
func nativeEntryGate() bool {return true}
