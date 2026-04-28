package modules

import (
	vacancyhandler "parser/internal/app/adapters/priimary/http/handlers/vacancies"
	"parser/internal/app/adapters/priimary/http/middlewares"
	"parser/internal/app/adapters/priimary/http/routes"
	"parser/internal/app/adapters/secondary/parser"
	"parser/internal/app/adapters/secondary/repositories/vacancy"
	"parser/internal/app/application/ports"
	vacancyservice "parser/internal/app/application/services/vacancies"

	"go.uber.org/fx"
)

var Parsers = fx.Module("parsers",
	fx.Provide(
		fx.Annotate(
			parser.New,
			fx.As(new(ports.Parser)),
		),
	),
)

var Repositories = fx.Module("repositories",
	fx.Provide(
		fx.Annotate(
			vacancyrepo.NewRepository,
			fx.As(new(ports.VacancyRepository)),
		),
	),
)

var Services = fx.Module("services",
	fx.Provide(vacancyservice.New))

var Handlers = fx.Module("handlers",
	fx.Provide(vacancyhandler.New))

var Middlewares = fx.Module("middlewares",
	fx.Invoke(middlewares.Register))

var Routes = fx.Module("routes",
	fx.Invoke(routes.Register))
