package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ghodss/go-yaml"
	"github.com/spf13/cobra"
)

var baseGeneratorCmd = &cobra.Command{
	Use:  "generate-base destination",
	Args: cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		libDir := args[0]
		packages3d := args[1]
		output := args[2]

		libTag, err := gitTag(libDir)
		if err != nil {
			return err
		}
		modelTag, err := gitTag(packages3d)
		if err != nil {
			return err
		}
		if libTag != modelTag {
			return fmt.Errorf("git tags mismatch: %s != %s", libTag, modelTag)
		}

		_ = os.RemoveAll(output)

		dir, err := os.ReadDir(libDir)
		if err != nil {
			return err
		}
		for _, entry := range dir {
			if !strings.HasSuffix(entry.Name(), ".pretty") {
				continue
			}
			pkgName := strings.TrimSuffix(entry.Name(), ".pretty")

			pkgOutputDir := filepath.Join(output, pkgName)

			if err := os.MkdirAll(pkgOutputDir, 0755); err != nil {
				return err
			}

			libFile := &LibraryFile{
				Name:       pkgName,
				Version:    libTag,
				ModelsPath: "${KIPRJMOD}/Base.3dmodels",
				Env:        []string{"KICAD9_3DMODEL_DIR:" + packages3d},
			}

			fmt.Println(filepath.Join(libDir, entry.Name()))
			footprintsDir, err := os.ReadDir(filepath.Join(libDir, entry.Name()))
			if err != nil {
				return err
			}
			for _, footprint := range footprintsDir {
				if !strings.HasSuffix(footprint.Name(), ".kicad_mod") {
					continue
				}
				libFile.ExtraFootprints = append(libFile.ExtraFootprints, FootprintInput{
					File: filepath.Join(libDir, entry.Name(), footprint.Name()),
				})
			}

			bin, err := yaml.Marshal(libFile)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(pkgOutputDir, "library.yaml"), bin, 0644); err != nil {
				return fmt.Errorf("failed to write library %s: %w", pkgName, err)
			}

			if err := build(libFile, filepath.Join(pkgOutputDir, "build"), ""); err != nil {
				return fmt.Errorf("failed to build %s: %w", pkgName, err)
			}
		}
		return nil
	},
}

func gitTag(dir string) (string, error) {
	git := exec.Command("git", "describe", "--exact-match", "--tags")
	git.Dir = dir
	tag, err := git.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(tag)), nil
}
