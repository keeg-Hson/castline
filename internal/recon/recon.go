package recon

import "runtime"

type Inventory struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	CPUs         int    `json:"cpus"`
}

func Local() Inventory { return Inventory{runtime.GOOS, runtime.GOARCH, runtime.NumCPU()} }
