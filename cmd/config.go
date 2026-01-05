package cmd

import (
	"fmt"
	"os"

	"g0.codeh.io/chapgx/mache-cli/mache"
	"github.com/alecthomas/chroma/quick"
	. "github.com/chapgx/assert/v2"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
	"gopkg.in/yaml.v3"
)

var ConfigCmd = &rhombifer.Command{
	Name:      "config",
	ShortDesc: "sets configuration",
	Run: func(args ...string) error {
		cfg, e := mache.GetConfig()
		if e == mache.ErrConfigNotInitialized {
			fmt.Println("configuration not initialized")
			return nil
		}

		if e != nil {
			return e
		}

		b, e := yaml.Marshal(&cfg)
		if e != nil {
			return e
		}

		fmt.Println("")
		e = quick.Highlight(os.Stdout, string(b), "yaml", "terminal16m", "monokai")
		if e != nil {
			return e
		}
		fmt.Println("")

		return nil
	},
}

var SubConfigServer = &rhombifer.Command{
	Name:      "server",
	ShortDesc: "Set server with mache resources",
	Run: func(args ...string) error {
		_, e := rhombifer.GetFlags()

		if e == rhombifer.ErroFoundFlagsIsNil {
			cfg, e := mache.GetConfig()
			if e == mache.ErrConfigNotInitialized {
				fmt.Println("configuration not set")
				return nil
			}

			if e != nil {
				return e
			}

			fmt.Println("sever:", cfg.Server)
			return nil
		}

		if e != nil {
			return e
		}

		hostf, e := rhombifer.FindFlag("set")
		if e != nil {
			return e
		}

		host := Must(hostf.GetSingleValue())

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

	r.AddSub(ConfigCmd)
}
