package cmd

import "github.com/spf13/cobra"

const (
	appName   = "s3ui"
	shortDesc = "A graphical CLI to download data from your S3 buckets"
	longDesc  = "S3UI is a graphical tool to view/download/upload/delete data to/from your S3 buckets"
)

var rootCmd = &cobra.Command{
	Use:   appName,
	Short: shortDesc,
	Long:  longDesc,
}

func init() {
	rootCmd.AddCommand(versionCmd())
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
