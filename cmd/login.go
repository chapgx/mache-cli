package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	. "github.com/chapgx/assert/v2"
	"github.com/racg0092/rhombifer"
	"github.com/racg0092/rhombifer/pkg/models"
)

type Cookie struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Domain  string    `json:"domain"`
	Expires time.Time `json:"expires"`
	Value   string    `json:"value"`
}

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

		resp, e := http.Post("https://mache.cgrichard.dev/login", "application/json", rw)
		if e != nil {
			return e
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			fmt.Println("error login in", resp.Status)
			return nil
		}

		var cookie Cookie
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

		token, e := io.ReadAll(resp.Body)
		if e != nil {
			return e
		}

		home := filepath.Join(os.Getenv("HOME"), ".cache", "mache")
		e = os.Mkdir(home, os.ModePerm)
		if os.IsExist(e) {
			e = nil
		}

		if e != nil {
			return e
		}

		e = os.WriteFile(filepath.Join(home, "auth"), token, os.ModePerm)
		if e != nil {
			return e
		}

		jcookie, e := json.Marshal(cookie)
		if e != nil {
			return e
		}

		e = os.WriteFile(filepath.Join(home, "cookie.json"), jcookie, os.ModePerm)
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

func init() {
	root := rhombifer.Root()

	LoginCmd.AddFlags(login_password, loging_username)

	root.AddSub(LoginCmd)
}
