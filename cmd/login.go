package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"g0.codeh.io/chapgx/mache-cli/mache"
	. "github.com/chapgx/assert/v2"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
)

var LoginCmd = &rhombifer.Command{
	Name:      "login",
	ShortDesc: "Authenticate with the mache server",
	Run: func(args ...string) error {
		uflag, _ := rhombifer.FindFlag("user")
		upass, _ := rhombifer.FindFlag("pass")

		if uflag == nil || upass == nil {
			return fmt.Errorf("username or/and password missing")
		}

		user := Must(uflag.GetSingleValue())
		pass := Must(upass.GetSingleValue())

		if user == "" || pass == "" {
			return fmt.Errorf("username and/or password is nil")
		}

		payload := fmt.Sprintf(`{"username":%q, "password": %q}`, user, pass)
		var rw io.ReadWriter = bytes.NewBuffer([]byte(payload))

		cfg, e := mache.GetConfig()
		if e != nil {
			return e
		}

		forceflag, _ := rhombifer.FindFlag("f", "force")

		if cfg.Credential.Managed == mache.ManagerKeyring && cfg.Credential.Initialized && forceflag == nil {
			//TODO: i have to add the --forece/-f flag logic
			return fmt.Errorf("credential manager already initialized. if you want to overwrite please use --force or -f")
		}

		resp, e := http.Post(fmt.Sprintf("%s/login", cfg.Server), "application/json", rw)
		if e != nil {
			return e
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {

			if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized {
				fmt.Printf("error login in %s. Wrong username or password", user)
				return nil
			}

			return fmt.Errorf("error login in. %s", resp.Status)
		}

		var cookie mache.Cookie
		for _, c := range resp.Cookies() {
			if c.Name != "mache-web" {
				continue
			}

			cookie.Name = c.Name
			cookie.Path = c.Path
			cookie.Domain = c.Domain
			cookie.Expires = c.Expires
			cookie.Value = c.Value
			break
		}

		if cookie.Name == "" {
			return fmt.Errorf("could not find cookie sent from the server")
		}
		cfg.Credential.Cookie = cookie
		e = cfg.Write()
		if e != nil {
			return e
		}

		token, e := io.ReadAll(resp.Body)
		if e != nil {
			return e
		}

		//INFO: first time accessing keyring or we are overwritting keyring if config is set to use KeyRing
		if cfg.Credential.Managed == mache.ManagerKeyring {
			e = mache.SavePasswordToKeyRing(user, pass, string(token))
			if e != nil {
				return e
			}
			cfg.Credential.Initialized = true
		}

		if cfg.Credential.Managed == mache.ManagerCache {
			cfg.Credential.Token = string(token)
		}

		e = cfg.Write()
		if e != nil {
			return e
		}

		fmt.Println("logged in")
		return nil
	},
}

var loging_username = &models.Flag{
	Name:     "user",
	Short:    "Username",
	Required: true,
}

var login_password = &models.Flag{
	Name:     "pass",
	Short:    "Password",
	Required: true,
}

var login_force = &models.Flag{
	Name:        "force",
	ShortFormat: "f",
	Short:       "forces a re-authentication",
}

func init() {
	root := rhombifer.Root()

	LoginCmd.AddFlags(login_password, loging_username, login_force)

	root.AddSub(LoginCmd)
}
