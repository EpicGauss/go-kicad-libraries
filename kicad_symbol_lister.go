package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list library-file",
	Short: "List all symbols in a KiCad symbol file",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		footprintDirs, err := defaultFootprintDirs("")
		if err != nil {
			return err
		}

		symFile := args[0]
		baseName := strings.TrimSuffix(filepath.Base(symFile), ".kicad_sym")
		if len(args) > 1 {
			symbols, err := parseSymbolFile(&SymbolInput{
				File:       symFile,
				Footprints: args[1:],
			}, footprintDirs, []string{})
			if err != nil {
				return err
			}
			for _, symbol := range symbols {
				inspect(symbol)
			}
			return nil
		}
		symbols, err := parseSymbolFile(&SymbolInput{
			File: symFile,
			Footprints: []string{
				baseName + ":" + filepath.Join(filepath.Dir(symFile), baseName+".pretty"),
			},
			Env: []string{
				fmt.Sprintf("KIPRJMOD:%s", filepath.Dir(symFile)),
			},
		}, footprintDirs, []string{})
		if err != nil {
			return err
		}
		for _, symbol := range symbols {
			inspect(symbol)
		}
		return nil
	},
}

func inspect(symbol Symbol) {
	fmt.Println(symbol.Name)
	fmt.Println(" footprint:  " + symbol.Footprint)
	fmt.Println(" model:  " + symbol.Model)
	fmt.Println()
}
