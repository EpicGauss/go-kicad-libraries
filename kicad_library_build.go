package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ghodss/go-yaml"
	"github.com/mlilley/go-sexpr"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build description-file destination-folder",
	Short: "Build library from description file",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		temp, err := os.MkdirTemp("", "kicad-library-build-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(temp)

		destinationFolder := args[1]
		descriptionFile, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		library := &LibraryFile{}
		if err := yaml.Unmarshal(descriptionFile, library); err != nil {
			return err
		}

		return build(library, destinationFolder, temp)
	},
}

func build(library *LibraryFile, destinationFolder, temp string) error {
	footprintDirs, err := defaultFootprintDirs(library.BaseFootprints)
	if err != nil {
		return err
	}

	var allSymbols []Symbol
	for _, symbolFile := range library.Symbols {
		if symbolFile.Image != "" {
			if err := pullImage(symbolFile.Image, filepath.Join(temp, filepath.Base(symbolFile.Image))); err != nil {
				return err
			}
			e, err := os.ReadDir(filepath.Join(temp, filepath.Base(symbolFile.Image)))
			if err != nil {
				return err
			}
			for _, entry := range e {
				if strings.HasSuffix(entry.Name(), ".kicad_sym") {
					symbolFile.File = filepath.Join(temp, filepath.Base(symbolFile.Image), entry.Name())
					libName := strings.TrimSuffix(filepath.Base(entry.Name()), ".kicad_sym")
					symbolFile.Footprints = append(symbolFile.Footprints,
						fmt.Sprintf("%s:%s", libName, filepath.Join(temp, filepath.Base(symbolFile.Image), libName+".pretty")))
					symbolFile.Env = append(symbolFile.Env,
						fmt.Sprintf("KIPRJMOD:%s", filepath.Join(temp, filepath.Base(symbolFile.Image))),
					)
				}
			}
			symbols, err := parseSymbolFile(&symbolFile, footprintDirs, library.Env)
			if err != nil {
				return fmt.Errorf("cannot parse symbol file %s: %v", symbolFile.File, err)
			}
			allSymbols = append(allSymbols, symbols...)
		} else {
			symbols, err := parseSymbolFile(&symbolFile, footprintDirs, library.Env)
			if err != nil {
				return fmt.Errorf("cannot parse symbol file %s: %v", symbolFile.File, err)
			}
			allSymbols = append(allSymbols, symbols...)
		}
	}

	_ = os.RemoveAll(destinationFolder)
	if err := os.Mkdir(destinationFolder, 0755); err != nil {
		return err
	}
	prettyDir := filepath.Join(destinationFolder, fmt.Sprintf("%s.pretty", library.Name))
	if err := os.Mkdir(prettyDir, 0755); err != nil {
		return err
	}
	modelsDir := filepath.Join(destinationFolder, fmt.Sprintf("%s.3dmodels", library.Name))
	if err := os.Mkdir(modelsDir, 0755); err != nil {
		return err
	}

	output := "(kicad_symbol_lib (version 20220914) (generator kicad_symbol_editor)"
	for _, symbol := range allSymbols {
		if symbol.Footprint != "" {
			rewriteFootprintPath(&symbol, library)

			if err := copyFootprint(&symbol, prettyDir, library); err != nil {
				return err
			}
		}

		if symbol.Model != "" {
			if err := exec.Command("cp", symbol.Model, modelsDir).Run(); err != nil {
				return err
			}
		}

		output += "\n" + symbol.Sexpr.String()
	}
	output += ")"

	for _, footprint := range library.ExtraFootprints {
		file, err := os.Open(footprint.File)
		if err != nil {
			return err
		}
		defer file.Close()

		parse, err := sexpr.Parse(bufio.NewReader(file))
		if err != nil {
			return fmt.Errorf("cannot parse footprint file %s: %v", footprint, err)
		}

		model, err := findModel(footprint.File, append(library.Env, footprint.Env...))
		if err != nil {
			return err
		}
		if model != "" {
			models := parse.FindChildrenByName("model", 2)
			for _, modelSexpr := range models {
				modelSexpr.Params()[0].Value().(*sexpr.SexprString).SetValue(filepath.Join(library.ModelsPath, filepath.Base(model)))
			}
			if err := exec.Command("cp", model, modelsDir).Run(); err != nil {
				return err
			}
		}

		if err := os.WriteFile(filepath.Join(prettyDir, filepath.Base(footprint.File)), []byte(parse.String()), 0644); err != nil {
			return err
		}
	}

	if err := os.WriteFile(filepath.Join(destinationFolder, fmt.Sprintf("%s.kicad_sym", library.Name)), []byte(output), 0644); err != nil {
		return err
	}

	compress := exec.Command("tar", "-C", destinationFolder, "-cvzf", filepath.Join(destinationFolder, fmt.Sprintf("%s-%s.tar.gz", library.Name, library.Version)), fmt.Sprintf("%s.kicad_sym", library.Name), fmt.Sprintf("%s.pretty", library.Name), fmt.Sprintf("%s.3dmodels", library.Name))
	compress.Stdout = os.Stdout
	compress.Stderr = os.Stderr
	return compress.Run()
}

func copyFootprint(symbol *Symbol, destinationDir string, library *LibraryFile) error {
	file, err := os.Open(symbol.Footprint)
	if err != nil {
		return err
	}
	defer file.Close()

	parse, err := sexpr.Parse(bufio.NewReader(file))
	if err != nil {
		return err
	}

	if symbol.Model != "" {
		models := parse.FindChildrenByName("model", 2)
		for _, model := range models {
			model.Params()[0].Value().(*sexpr.SexprString).SetValue(filepath.Join(library.ModelsPath, filepath.Base(symbol.Model)))
		}
	}

	return os.WriteFile(filepath.Join(destinationDir, filepath.Base(symbol.Footprint)), []byte(parse.String()), 0644)
}

func rewriteFootprintPath(symbol *Symbol, library *LibraryFile) {
	symbol.Sexpr.FindChild(func(s *sexpr.Sexpr, d int) bool {
		return strings.EqualFold(s.Name(), "property") && strings.EqualFold(s.Params()[0].Value().(*sexpr.SexprString).Value(), "Footprint")
	}, 10).Params()[1].Value().(*sexpr.SexprString).SetValue(fmt.Sprintf("%s:%s", library.Name, strings.TrimSuffix(filepath.Base(symbol.Footprint), ".kicad_mod")))
}
