package main

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:   "pull image destination",
	Short: "Download a library to a local folder",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		refStr := args[0]
		dest := args[1]

		if err := pullImage(refStr, dest); err != nil {
			return err
		}

		fmt.Println(dest)
		return nil
	},
}

func pullImage(refStr, dest string) error {
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}

	ref, err := name.ParseReference(refStr)
	if err != nil {
		return err
	}

	img, err := remote.Image(ref)
	if err != nil {
		return err
	}

	layers, err := img.Layers()
	if err != nil {
		return err
	}

	for _, l := range layers {
		rc, err := l.Uncompressed()
		if err != nil {
			return err
		}

		tr := tar.NewReader(rc)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				rc.Close()
				return err
			}

			relPath := filepath.FromSlash(hdr.Name)
			if strings.HasPrefix(relPath, string(os.PathSeparator)) {
				relPath = strings.TrimPrefix(relPath, string(os.PathSeparator))
			}
			dstPath := filepath.Join(dest, relPath)
			cleanDest := filepath.Clean(dest) + string(os.PathSeparator)
			cleanDst := filepath.Clean(dstPath) + func() string {
				if strings.HasSuffix(dstPath, string(os.PathSeparator)) {
					return string(os.PathSeparator)
				}
				return ""
			}()
			if !strings.HasPrefix(cleanDst, cleanDest) {
				rc.Close()
				return fmt.Errorf("entrée tar invalide: sortie du dossier destination: %s", hdr.Name)
			}

			switch hdr.Typeflag {
			case tar.TypeDir:
				if err := os.MkdirAll(dstPath, hdr.FileInfo().Mode()); err != nil {
					rc.Close()
					return err
				}
			case tar.TypeSymlink:
				_ = os.Remove(dstPath)
				if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
					rc.Close()
					return err
				}
				if err := os.Symlink(hdr.Linkname, dstPath); err != nil {
					rc.Close()
					return err
				}
			case tar.TypeReg, tar.TypeRegA:
				if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
					rc.Close()
					return err
				}
				f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, hdr.FileInfo().Mode())
				if err != nil {
					rc.Close()
					return err
				}
				if _, err := io.Copy(f, tr); err != nil {
					f.Close()
					rc.Close()
					return err
				}
				f.Close()
			case tar.TypeLink:
				target := filepath.Join(dest, filepath.FromSlash(hdr.Linkname))
				if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
					rc.Close()
					return err
				}
				_ = os.Remove(dstPath)
				if err := os.Link(target, dstPath); err != nil {
					rc.Close()
					return err
				}
			default:
			}
		}

		rc.Close()
	}
	return nil
}
