package parser_workers

import "go.uber.org/fx"

var Module = fx.Module("scheduler",
	fx.Provide(NewScheduler, NewWorkers),
	fx.Invoke(Run))
