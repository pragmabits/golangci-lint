package paircheck

import (
	"github.com/pragmabits/precept/paircheck"

	"github.com/golangci/golangci-lint/v2/pkg/config"
	"github.com/golangci/golangci-lint/v2/pkg/goanalysis"
	"github.com/golangci/golangci-lint/v2/pkg/golinters/internal"
)

func New(settings *config.PaircheckSettings) *goanalysis.Linter {
	cfg, err := toConfig(settings)
	if err != nil {
		internal.LinterLogger.Fatalf("paircheck: %v", err)
	}

	analyzer, err := paircheck.New(cfg)
	if err != nil {
		internal.LinterLogger.Fatalf("paircheck: %v", err)
	}

	return goanalysis.
		NewLinterFromAnalyzer(analyzer).
		WithLoadMode(goanalysis.LoadModeTypesInfo)
}

func toConfig(settings *config.PaircheckSettings) (paircheck.Config, error) {
	if settings == nil {
		return paircheck.Config{}, nil
	}

	cfg := paircheck.Config{Failures: settings.Failures}

	for i := range settings.Rules {
		rule, err := toRule(&settings.Rules[i])
		if err != nil {
			return paircheck.Config{}, err
		}

		cfg.Rules = append(cfg.Rules, rule)
	}

	return cfg, nil
}

func toRule(settings *config.PaircheckRule) (paircheck.Rule, error) {
	transfer, err := toTransfer(settings.Transfer)
	if err != nil {
		return paircheck.Rule{}, err
	}

	satisfiers := make([]paircheck.Call, 0, len(settings.Satisfiers))
	for _, satisfier := range settings.Satisfiers {
		satisfiers = append(satisfiers, paircheck.Call(satisfier))
	}

	implementations := make([]paircheck.Implementation, 0, len(settings.Implementations))
	for _, implementation := range settings.Implementations {
		implementations = append(implementations, paircheck.Implementation(implementation))
	}

	return paircheck.Rule{
		ID:              settings.ID,
		Trigger:         paircheck.Call(settings.Trigger),
		Satisfiers:      satisfiers,
		OpenOnError:     settings.OpenOnError,
		DeferredClosure: paircheck.Coverage(settings.DeferredClosure),
		Transfer:        transfer,
		RequireDefer:    settings.RequireDefer,
		Idempotent:      settings.Idempotent,
		DeferFirst:      settings.DeferFirst,
		OnSuccess:       settings.OnSuccess,
		Implementations: implementations,
	}, nil
}

func toTransfer(settings config.PaircheckTransfer) (paircheck.Transfer, error) {
	if settings.Word == "" {
		return paircheck.Transfer{
			Return:   settings.Return,
			Store:    settings.Store,
			Argument: settings.Argument,
		}, nil
	}

	var transfer paircheck.Transfer

	err := transfer.UnmarshalText([]byte(settings.Word))
	if err != nil {
		return paircheck.Transfer{}, err
	}

	return transfer, nil
}
