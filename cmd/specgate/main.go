package main

import (
	"os"

	"github.com/whiteye8780/specgate/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
