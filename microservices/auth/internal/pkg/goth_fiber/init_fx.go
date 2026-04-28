package goth_fiber

import "go.uber.org/fx"

var Module = fx.Module("goth_fiber", fx.Invoke(
	LoadOauthProviders))
