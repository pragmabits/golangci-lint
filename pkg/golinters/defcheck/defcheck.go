package defcheck

import (
	"github.com/pragmabits/precept/defcheck"

	"github.com/golangci/golangci-lint/v2/pkg/config"
	"github.com/golangci/golangci-lint/v2/pkg/goanalysis"
	"github.com/golangci/golangci-lint/v2/pkg/golinters/internal"
)

func New(settings *config.DefcheckSettings) *goanalysis.Linter {
	analyzer, err := defcheck.New(toConfig(settings))
	if err != nil {
		internal.LinterLogger.Fatalf("defcheck: %v", err)
	}

	return goanalysis.
		NewLinterFromAnalyzer(analyzer).
		WithLoadMode(goanalysis.LoadModeTypesInfo)
}

func toConfig(settings *config.DefcheckSettings) defcheck.Config {
	if settings == nil {
		return defcheck.Config{}
	}

	cfg := defcheck.Config{}

	for _, rule := range settings.Rules {
		kinds := make([]defcheck.Kind, 0, len(rule.Kinds))
		for _, kind := range rule.Kinds {
			kinds = append(kinds, defcheck.Kind(kind))
		}

		cfg.Rules = append(cfg.Rules, defcheck.Rule{
			Pattern: rule.Pattern,
			Kinds:   kinds,
			Message: rule.Message,
		})
	}

	return cfg
}
