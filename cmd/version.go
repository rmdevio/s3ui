package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/rmdevio/s3ui/internal/color"
	"github.com/spf13/cobra"
)

const (
	DEFAULT_VERSION = "1.0.0"

	VERSION = "VERSION"
)

func versionCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Long:  "Print S3UI version",
		Run: func(*cobra.Command, []string) {
			printVersion()
		},
	}

	return command
}

func printVersion() {
	curDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	var version string
	bytes, err := os.ReadFile(path.Join(curDir, VERSION))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			version = DEFAULT_VERSION
		} else {
			panic(err)
		}
	}

	version = string(bytes)
	segments := strings.Split(version, ".")
	if len(segments) != 3 {
		panic(errors.New("invalid version format"))
	}

	fmt.Fprintf(os.Stdout, "%-20s %s", color.Colorize("Version:"), version)
}
