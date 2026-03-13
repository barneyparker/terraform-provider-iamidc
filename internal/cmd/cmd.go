package cmd

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/bparkeyparker/terraform-provider-iamidc/internal/provider"
	tfplugin "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var (
	version = "0.1.0"
)

func Run() int {
	debugFlag := flag.Bool("debug", false, "Start provider in debug mode.")
	flag.Parse()

	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))

	log.Printf("Starting terraform-provider-iamidc@%s...", version)

	serveOpts := providerserver.ServeOpts{
		Address:         "registry.terraform.io/bparkeyparker/iamidc",
		Debug:           *debugFlag,
		ProtocolVersion: 6,
	}

	err := providerserver.Serve(
		context.Background(),
		func() tfplugin.Provider { return provider.New() },
		serveOpts,
	)
	if err != nil {
		log.Fatal(err)
		return 1
	}
	return 0
}

func init() {
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))
	log.SetOutput(os.Stderr)
}
