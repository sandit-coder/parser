package goth_fiber

import (
	"Hog-auth/internal/app/configs"

	"github.com/markbates/goth"
	"github.com/markbates/goth/providers/google"
)

func LoadOauthProviders(oauthConfigs configs.Oauth) {
	provider := google.New(
		oauthConfigs.Google.ClientID,
		oauthConfigs.Google.ClientSecret,
		oauthConfigs.Google.RedirectURL,
		"openid", "profile", "email")

	provider.SetPrompt("select_account")

	goth.UseProviders(provider)
}
