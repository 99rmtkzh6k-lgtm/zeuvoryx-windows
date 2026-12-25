//go:build !windows

package engine

func protectedRoots() ([]string, error)                     { return nil, nil }
func maybeSignature(path string, data []byte, hit *Finding) {}
