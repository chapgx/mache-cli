package mache

import (
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"
)

// SavePasswordToKeyRing saved the user password and access token to the keyring
func SavePasswordToKeyRing(password, access_token string) error {
	app := "mache-cli"
	u := GetUser()
	pass := fmt.Sprintf("%s$%s", password, access_token)
	e := keyring.Set(app, u, pass)
	if e != nil {
		return e
	}
	return nil
}

// GetAccessTokenFromKeyRing retrieves the access token from the keyring
func GetAccessTokenFromKeyRing() (string, error) {
	_, access_token, e := get_secret_from_keyring()
	if e != nil {
		return "", e
	}
	return access_token, nil
}

// GetPasswordFromKeyRing retrieves the password from the keyring
func GetPasswordFromKeyRing() (string, error) {
	pass, _, e := get_secret_from_keyring()
	if e != nil {
		return "", e
	}
	return pass, nil
}

func get_secret_from_keyring() (pass, access_token string, e error) {
	app := "mache-cli"
	u := GetUser()
	secret, e := keyring.Get(app, u)
	if e != nil {
		return "", "", e
	}
	parts := strings.Split(secret, "$")
	pass = parts[0]
	access_token = parts[1]
	return pass, access_token, nil
}
