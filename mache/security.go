package mache

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	. "github.com/chapgx/assert/v2"
	"github.com/zalando/go-keyring"
)

// SavePasswordToKeyRing saved the user password and access token to the keyring
func SavePasswordToKeyRing(username, password, access_token string) error {
	app := "mache-cli"
	u := GetUser()
	secret := fmt.Sprintf("%s$%s$%s", username, password, access_token)
	e := keyring.Set(app, u, secret)
	if e != nil {
		return e
	}
	return nil
}

// GetAccessTokenFromKeyRing retrieves the access token from the keyring
func GetAccessTokenFromKeyRing() (string, error) {
	_, _, access_token, e := get_secret_from_keyring()
	if e != nil {
		return "", e
	}
	return access_token, nil
}

// GetPasswordFromKeyRing retrieves the password from the keyring
func GetPasswordFromKeyRing() (string, error) {
	_, pass, _, e := get_secret_from_keyring()
	if e != nil {
		return "", e
	}
	return pass, nil
}

func get_secret_from_keyring() (username, pass, access_token string, e error) {
	app := "mache-cli"
	u := GetUser()
	secret, e := keyring.Get(app, u)
	if e != nil {
		return "", "", "", e
	}
	parts := strings.Split(secret, "$")
	username = parts[0]
	pass = parts[1]
	access_token = parts[2]
	return username, pass, access_token, nil
}

// Relogin attempts to relogin on ACCESS_EXP if the config model is set for keyring
func Relogin() bool {
	fmt.Println("atempting re-authentication")
	cfg, e := GetConfig()
	Assert(e == nil, e) //INFO: somehting went extremely wrong

	if cfg.Credential.Managed != ManagerKeyring {
		return false
	}

	e = relogin(cfg)
	if e != nil {
		fmt.Println(e)
		return false
	}

	return true
}

func relogin(cfg *Config) error {

	user, pass, _, e := get_secret_from_keyring()
	if e != nil {
		return e
	}

	payload := fmt.Sprintf(`{"username":%q, "password": %q}`, user, pass)
	var rw io.ReadWriter = bytes.NewBuffer([]byte(payload))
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

	cfg.Credential.Cookie = cookie
	e = cfg.Write()
	if e != nil {
		return e
	}

	token, e := io.ReadAll(resp.Body)
	if e != nil {
		return e
	}

	e = SavePasswordToKeyRing(user, pass, string(token))
	if e != nil {
		return e
	}

	e = cfg.Write()
	if e != nil {
		return e
	}

	return nil
}
