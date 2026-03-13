//go:build !test
// +build !test

package main

import (
	"os"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/cmd"
)

func main() {
	os.Exit(cmd.Run())
}
