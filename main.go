package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type rawGroupArtifact struct {
	rawGroup string
	artifact string
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	localrepo := filepath.Join(home, ".m2/repository")
	dejavu := map[rawGroupArtifact]struct{}{}

	filepath.Walk(localrepo, func(path string, info fs.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".pom") {
			return nil
		}

		rel, err := filepath.Rel(localrepo, path)
		if err != nil {
			return err
		}

		tmp := filepath.Dir(rel)
		// _ = filepath.Base(tmp)
		tmp = filepath.Dir(tmp)
		a := filepath.Base(tmp)
		g := filepath.Dir(tmp)

		ga := rawGroupArtifact{
			rawGroup: g,
			artifact: a,
		}

		_, exists := dejavu[ga]
		if exists {
			return nil
		}
		dejavu[ga] = struct{}{}

		g = strings.ReplaceAll(g, string(os.PathSeparator), ".")

		fmt.Printf("%s:%s\n", g, a)
		return nil
	})

	return nil
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}
