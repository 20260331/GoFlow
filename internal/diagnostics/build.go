package diagnostics

import "runtime"

type Build struct {
	GoVersion    string `json:"go_version"`
	Compiler     string `json:"compiler"`
	Architecture string `json:"architecture"`
}

func BuildInfo() Build {
	return Build{GoVersion: runtime.Version(), Compiler: runtime.Compiler, Architecture: runtime.GOOS + "/" + runtime.GOARCH}
}
