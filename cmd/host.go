package cmd

import "github.com/racg0092/rhombifer"

type Config struct {
	Host string `json:"host"`
}

var ConfigCmd = &rhombifer.Command{
	Name:      "config",
	ShortDesc: "adds a host to use for the remote server",
	Run: func(args ...string) error {
		return nil
	},
}

var ConfigAddCmd = &rhombifer.Command{
	Name:      "add",
	ShortDesc: "adds a configuration item",
	Run: func(args ...string) error {

		return nil
	},
}

func init() {
	r := rhombifer.Root()

	r.AddSub(ConfigCmd)
}
