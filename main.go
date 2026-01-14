package main

import (
	"fmt"

	_ "g0.codeh.io/chapgx/mache-cli/cmd"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/builtin"
	"github.com/racg0092/rhombifer/pkg/text"
)

func main() {
	if e := rhombifer.Start(); e != nil {
		txt := text.Red(e.Error())
		fmt.Printf("\n%s\n", txt)
	}

}

func init() {
	cfg := rhombifer.GetConfig()
	cfg.RunHelpIfNoInput = true

	help := builtin.HelpCommand(nil, nil)
	root := rhombifer.Root()
	root.LongDesc = `
MACHE-CLI
CLI for interacting with the Mache web components
`
	root.AddSub(&help)
}
