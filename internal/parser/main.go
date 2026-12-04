// Package parser is a wrapper around compose-go to parse compose files.
package parser

import (
	"context"
	"os"
	"path/filepath"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/compose-spec/compose-go/v2/types"
	"katenary.io/internal/logger"
)

func init() {
	// prepend compose.katenary.yaml to the list of default override file names
	cli.DefaultOverrideFileNames = append([]string{
		"compose.katenary.yml",
		"compose.katenary.yaml",
	}, cli.DefaultOverrideFileNames...)
	// add podman-compose files
	cli.DefaultOverrideFileNames = append(cli.DefaultOverrideFileNames,
		[]string{
			"podman-compose.katenary.yml",
			"podman-compose.katenary.yaml",
			"podman-compose.yml",
			"podman-compose.yaml",
		}...)
}

// Parse compose files and return a project. The project is parsed with dotenv, osenv and profiles.
func Parse(profiles []string, envFiles []string, dockerComposeFile ...string) (*types.Project, error) {
	if len(dockerComposeFile) > 0 {
		dockerComposeFile = appendOverrideFile(dockerComposeFile)
	}

	// resolve absolute paths of envFiles
	for i := range envFiles {
		var err error
		envFiles[i], err = filepath.Abs(envFiles[i])
		if err != nil {
			logger.Fatal(err)
		}
	}

	opts := []cli.ProjectOptionsFn{
		cli.WithProfiles(profiles),
		cli.WithInterpolation(true),
		cli.WithEnvFiles(envFiles...),
		cli.WithOsEnv,
		cli.WithDotEnv,
		cli.WithNormalization(true),
		cli.WithResolvedPaths(false),
	}

	if len(dockerComposeFile) == 0 {
		opts = append(opts, cli.WithDefaultConfigPath)
	}

	options, err := cli.NewProjectOptions(dockerComposeFile, opts...)
	if err != nil {
		return nil, err
	}
	ctx := context.TODO()
	return cli.ProjectFromOptions(ctx, options)
}

// appendOverrideFile adds the first existing override file (compose.katenary.yaml,
// compose.override.yaml, podman-compose.yaml, ...) to the list of compose files.
// compose-go only discovers override files when it discovers the default compose
// file itself, so explicitly given compose files would otherwise skip them.
func appendOverrideFile(files []string) []string {
	seen := make(map[string]struct{}, len(files))
	for _, f := range files {
		seen[filepath.Base(f)] = struct{}{}
	}
	for _, name := range cli.DefaultOverrideFileNames {
		if _, ok := seen[name]; ok {
			continue
		}
		if _, err := os.Stat(name); err != nil {
			continue
		}
		return append(files, name)
	}
	return files
}
