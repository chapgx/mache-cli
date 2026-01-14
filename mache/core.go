package mache

const (
	UPLOAD_ACCESS_EXP          = "ACCESS_EXP"
	UPLOAD_NOTAUTH_HEADER_RECV = "NOTAUTH HEADER RECV"
	UPLOAD_NOTAUTH             = "NOTAUTH"
)

// GetAccessToken returns the access token for the mache server.
// This could panic if config is set to keyring and keyring fails
func GetAccessToken() string {
	cfg, e := GetConfig()
	if e != nil {
		panic(e)
	}

	if cfg.Credential.Managed == ManagerCache {
		//WARN: this may need a validation check to make sure there is no nil token
		return cfg.Credential.Token
	}

	accestoken, e := GetAccessTokenFromKeyRing()
	if e != nil {
		//TODO: maybe should return an error instead of panicking
		panic(e)
	}

	return accestoken
}
