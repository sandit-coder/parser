package validator

import "go.uber.org/fx"

var Modules = fx.Module("Validator", fx.Provide(
	New,
	NewFiberValidator))
