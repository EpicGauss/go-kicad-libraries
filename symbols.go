package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mlilley/go-sexpr"
	"github.com/sirupsen/logrus"
)

func parseSymbolFile(input *SymbolInput, footprintDirs map[string]string, libraryEnv []string) ([]Symbol, error) {
	symFile := input.File

	if !strings.HasSuffix(symFile, ".kicad_sym") {
		return nil, errors.New("input must be to a .kicad_sym directory")
	}

	for _, footprint := range input.Footprints {
		split := strings.SplitN(footprint, ":", 2)
		footprintDirs[split[0]] = split[1]
	}

	file, err := os.Open(symFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	parse, err := sexpr.Parse(bufio.NewReader(file))
	if err != nil {
		return nil, err
	}

	var output []Symbol
	for _, param := range parse.Params() {
		cast, ok := param.Value().(*sexpr.Sexpr)
		if !ok {
			continue
		}

		if cast.Name() != "symbol" {
			continue
		}

		if len(cast.Params()) == 0 {
			continue
		}

		if len(input.Filter) > 0 && !slices.Contains(input.Filter, symbolName(cast)) {
			continue
		}

		symbol, err := foo(cast, footprintDirs, append(libraryEnv, input.Env...))
		if err != nil {
			logrus.Error(err)
			continue
		}
		output = append(output, *symbol)
	}

	return output, nil
}

func defaultFootprintDirs(base string) (map[string]string, error) {
	footprintDirs := make(map[string]string)

	if base != "" {
		entries, err := os.ReadDir(base)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".pretty") {
				footprintDirs[strings.TrimSuffix(entry.Name(), ".pretty")] = filepath.Join(base, entry.Name())
			}
		}
	}

	return footprintDirs, nil
}

type Symbol struct {
	Name      string
	Footprint string
	Model     string

	Sexpr *sexpr.Sexpr
}

func foo(symbol *sexpr.Sexpr, footprintDirs map[string]string, env []string) (*Symbol, error) {
	symbolName := symbolName(symbol)

	footprintDef := symbol.FindChild(func(s *sexpr.Sexpr, d int) bool {
		return strings.EqualFold(s.Name(), "property") && strings.EqualFold(s.Params()[0].Value().(*sexpr.SexprString).Value(), "Footprint")
	}, 10).Params()[1].Value().(*sexpr.SexprString).Value()

	if footprintDef == "" {
		return &Symbol{
			Name:  symbolName,
			Sexpr: symbol,
		}, nil
	}

	split := strings.SplitN(footprintDef, ":", 2)
	if len(split) != 2 {
		return nil, fmt.Errorf("invalid symbol %s: footprint '%s' cannot be split in 2", symbolName, footprintDef)
	}

	footprintDir, ok := footprintDirs[split[0]]
	if !ok {
		return nil, fmt.Errorf("invalid symbol %s: footprint lookup directory %s not found", symbolName, split[0])
	}

	footprint := filepath.Join(footprintDir, split[1]+".kicad_mod")
	if _, err := os.Stat(footprint); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("invalid symbol %s: footprint %s not found", symbolName, footprint)
		}
		return nil, fmt.Errorf("invalid symbol %s: cannot read footprint %s: %v", symbolName, footprint, err)
	}

	model, err := findModel(footprint, env)
	if err != nil {
		return nil, fmt.Errorf("invalid symbol %s: cannot find model: %v", symbolName, err)
	}
	if model == "" {
		logrus.Warnf("symbol %s: model not found", symbolName)
	}

	return &Symbol{
		Name:      symbolName,
		Footprint: footprint,
		Model:     model,
		Sexpr:     symbol,
	}, nil
}

func symbolName(symbol *sexpr.Sexpr) string {
	return symbol.Params()[0].Value().(*sexpr.SexprString).Value()
}

func findModel(footprint string, env []string) (string, error) {
	file, err := os.Open(footprint)
	if err != nil {
		return "", err
	}
	defer file.Close()

	parse, err := sexpr.Parse(bufio.NewReader(file))
	if err != nil {
		return "", err
	}

	model := parse.FindChildByName("model", 2)
	if model == nil {
		return "", nil
	}

	rel := model.Params()[0].Value().(*sexpr.SexprString).Value()

	for _, e := range env {
		split := strings.SplitN(e, ":", 2)
		rel = strings.ReplaceAll(rel, fmt.Sprintf("${%s}", split[0]), split[1])
		rel = strings.ReplaceAll(rel, fmt.Sprintf(":%s:", split[0]), split[1])
	}
	rel = filepath.Clean(rel)
	if _, err := os.Stat(rel); err != nil {
		logrus.Warnf("model %s not found", rel)
		return "", nil
	}
	return rel, nil
}
