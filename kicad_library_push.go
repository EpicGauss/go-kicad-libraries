package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	"github.com/spf13/cobra"
)

var imageTag string

var pushCmd = &cobra.Command{
	Use:   "push output-folder",
	Short: "Push a library to a container registry",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		folder := args[0]

		if imageTag == "" {
			return fmt.Errorf("image tag is required")
		}
		ref, err := name.NewTag(imageTag)
		if err != nil {
			return fmt.Errorf("invalid image tag %q: %v", imageTag, err)
		}

		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)

		if err := filepath.Walk(folder, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(folder, path)
			if err != nil {
				return err
			}
			if rel == "." {
				return nil
			}

			var linkTarget string
			if info.Mode()&os.ModeSymlink != 0 {
				lt, lerr := os.Readlink(path)
				if lerr != nil {
					return lerr
				}
				linkTarget = lt
			}
			hdr, err := tar.FileInfoHeader(info, linkTarget)
			if err != nil {
				return err
			}

			hdr.Name = filepath.ToSlash(rel)
			if info.IsDir() {
				if hdr.Name[len(hdr.Name)-1] != '/' {
					hdr.Name += "/"
				}
				if err := tw.WriteHeader(hdr); err != nil {
					return err
				}
				return nil
			}

			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				f, err := os.Open(path)
				if err != nil {
					return err
				}
				_, err = io.Copy(tw, f)
				f.Close()
				if err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}

		if err := tw.Close(); err != nil {
			return err
		}

		layer, err := tarball.LayerFromReader(&buf)
		if err != nil {
			return err
		}

		img, err := mutate.AppendLayers(empty.Image, layer)
		if err != nil {
			return err
		}

		if err := crane.Push(img, ref.String()); err != nil {
			return err
		}

		fmt.Println(ref.String())
		return nil
	},
}

func init() {
	pushCmd.Flags().StringVarP(&imageTag, "tag", "t", "", "Image tag to push")
}
