package store

import "runtime"

func currentOS() string {
	return runtime.GOOS
}

func currentArch() string {
	return runtime.GOARCH
}
