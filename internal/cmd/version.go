package cmd

import "fmt"

// Version is populated from the VERSION file by main.
var Version = "dev"

type VersionCmd struct{}

func (v *VersionCmd) Run() error {
	fmt.Println(Version)
	return nil
}
