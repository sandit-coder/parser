package fiber

import "go.uber.org/fx"

var Module = fx.Module("fiber",
	fx.Provide(
		New,
	), fx.Invoke(
		StartFiber,
	))
