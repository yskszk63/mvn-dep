package main

import (
	"encoding/xml"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type rawGroupArtifact struct {
	rawGroup string
	artifact string
}

func asRawGroupArtifact(target string) (*rawGroupArtifact, string) {
	r := new(rawGroupArtifact)

	parts := strings.SplitN(target, ":", 3)
	r.rawGroup = strings.ReplaceAll(parts[0], ".", string(os.PathSeparator))
	var v string

	if len(parts) > 1 {
		r.artifact = parts[1]
	}
	if len(parts) > 2 {
		v = parts[2]
	}

	return r, v
}

type mavenVersioning struct {
	Versions []string `xml:"versions>version"`
}

type mavenMetadata struct {
	XMLName    xml.Name        `xml:"metadata"`
	Versioning mavenVersioning `xml:"versioning"`
}

type mavenDependency struct {
	XMLName    xml.Name `xml:"dependency"`
	GroupId    string   `xml:"groupId"`
	ArtifactId string   `xml:"artifactId"`
	Version    string   `xml:"version"`
}

func printall(filtered map[rawGroupArtifact]struct{}) {
	keys := []string{}
	for k := range filtered {
		g := strings.ReplaceAll(k.rawGroup, string(os.PathSeparator), ".")
		keys = append(keys, fmt.Sprintf("%s:%s", g, k.artifact))
	}
	sort.Strings(keys)

	for _, k := range keys {
		fmt.Println(k)
	}
}

func printWithVersion(target rawGroupArtifact, versions []string) {
	g := strings.ReplaceAll(target.rawGroup, string(os.PathSeparator), ".")
	a := target.artifact
	for _, ver := range versions {
		fmt.Printf("%s:%s:%s\n", g, a, ver)
	}
}

func run(target string) error {
	filter, targetVer := asRawGroupArtifact(target)

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	localrepo := filepath.Join(home, ".m2/repository")
	seen := map[rawGroupArtifact]struct{}{}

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

		dir := filepath.Dir(rel)
		dir = filepath.Dir(dir)
		a := filepath.Base(dir)
		g := filepath.Dir(dir)

		if !strings.HasPrefix(g, filter.rawGroup) || !strings.HasPrefix(a, filter.artifact) {
			return nil
		}

		ga := rawGroupArtifact{
			rawGroup: g,
			artifact: a,
		}

		_, exists := seen[ga]
		if exists {
			return nil
		}
		seen[ga] = struct{}{}

		return nil
	})

	if len(seen) > 1 {
		printall(seen)
		return nil
	}

	var candidate rawGroupArtifact
	for k := range seen {
		candidate = k
	}
	if candidate != *filter {
		printall(seen)
		return nil
	}

	g := candidate.rawGroup
	if os.PathSeparator != '/' {
		g = strings.ReplaceAll(g, string(os.PathSeparator), "/")
	}
	url := fmt.Sprintf("https://repo1.maven.org/maven2/%s/%s/maven-metadata.xml", g, candidate.artifact)

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	dec := xml.NewDecoder(res.Body)
	var metadata mavenMetadata
	if err := dec.Decode(&metadata); err != nil {
		return err
	}

	var match string
	versions := []string{}
	for _, ver := range metadata.Versioning.Versions {
		if ver == targetVer {
			match = ver
			break
		}

		if !strings.HasPrefix(ver, targetVer) {
			continue
		}

		versions = append(versions, ver)
	}

	if match == "" {
		printWithVersion(candidate, versions)
		return nil
	}

	dep := mavenDependency{
		GroupId:    strings.ReplaceAll(candidate.rawGroup, string(os.PathSeparator), "."),
		ArtifactId: candidate.artifact,
		Version:    match,
	}

	enc := xml.NewEncoder(os.Stdout)
	enc.Indent("        ", "    ")
	if err := enc.Encode(&dep); err != nil {
		return err
	}
	if err := enc.Flush(); err != nil {
		return err
	}
	fmt.Println()

	return nil
}

func main() {
	var arg string
	if len(os.Args) > 1 {
		arg = os.Args[1]
	}

	if err := run(arg); err != nil {
		panic(err)
	}
}
