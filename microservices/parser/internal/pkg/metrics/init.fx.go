package metrics

import "go.uber.org/fx"

var Module = fx.Module("Metrics", fx.Invoke(
	Init))
