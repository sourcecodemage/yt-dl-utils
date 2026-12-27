package cmd

import "fmt"

// Version is the CLI version; override at build time with -ldflags "-X .../internal/cmd.Version=x.y.z".
var Version = "dev"

type VersionCmd struct{}

func (v *VersionCmd) Run() error {
	fmt.Println(Version)
	return nil
}
