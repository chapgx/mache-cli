package cmd

import (
	"g0.codeh.io/chapgx/mache-cli/mache"
	. "github.com/chapgx/assert/v2"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
)

var ConfigCmd = &rhombifer.Command{
	Name:      "config",
	ShortDesc: "sets configuration",
	Run: func(args ...string) error {
		cfg, e := mache.GetConfig()
		if e != nil {
			return e
		}

		get_flag, _ := rhombifer.FindFlag("get")
		if get_flag != nil {
			val, e := get_flag.GetSingleValue()
			if e != nil {
				return e
			}

			e = cfg.PrintProp(val)
			return e
		}

		e = cfg.Print()

		return e
	},
}

var config_cmdflag_get = &models.Flag{
	Name:  "get",
	Short: "get a specific configuration item",
}

var SubConfigServer = &rhombifer.Command{
	Name:      "server",
	ShortDesc: "Set server with mache resources",
	Run: func(args ...string) error {
		cfg, e := mache.GetConfig()
		if e != nil {
			return e
		}

		_, e = rhombifer.GetFlags()
		if e == rhombifer.ErroFoundFlagsIsNil {
			if e != nil {
				return e
			}

			e = cfg.PrintProp("server")
			return e
		}

		if e != nil {
			return e
		}

		hostf, e := rhombifer.FindFlag("set")
		if e != nil {
			return e
		}

		host := Must(hostf.GetSingleValue())
		//TODO: validate user input

		return mache.ConfigSetServer(host)
	},
}

var sub_config_server_flag = &models.Flag{
	Name:  "set",
	Short: "Sets the host server",
}

func init() {
	r := rhombifer.Root()

	SubConfigServer.AddFlags(sub_config_server_flag)
	ConfigCmd.AddSubs(SubConfigServer)
	ConfigCmd.AddFlags(config_cmdflag_get)

	r.AddSub(ConfigCmd)
}
