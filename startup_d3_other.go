//go:build !windows

package main

// The main caller only enters this branch on Windows.
func startupD3Acquire(role string) (func(), bool, error) {
	return func(){}, true, nil
}
