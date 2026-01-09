package cmd

import (
	"fmt"
	"os"
	"syscall"

	"github.com/jrmycanady/cronometer-export/export"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

type ExportType string

const (
	ExportTypeServings       ExportType = "servings"
	ExportTypeDailyNutrition ExportType = "daily-nutrition"
	ExportTypeExercises      ExportType = "exercises"
	ExportTypeNotes          ExportType = "notes"
	ExportTypeBiometrics     ExportType = "biometrics"
)

type CLIOpts struct {
	ExportOpts export.Opts
	Type       string
	Format     string

	OutputFile string
}

var cliOpts CLIOpts

const version = "1.1.0"

var rootCmd = &cobra.Command{
	Use:   "cronometer-export",
	Short: "Exports user data such as nutrition information from Cronometer.\nVersion: " + version,
	Run:   run,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {

	rootCmd.Flags().StringVarP(&cliOpts.Type, "type", "t", "servings", "The type of data to export. (servings | daily-nutrition | exercises | notes | biometrics")
	rootCmd.Flags().StringVarP(&cliOpts.ExportOpts.Start, "start-at", "s", "", "The start date in either RFC3339 or -d/m/y shorthand.")
	rootCmd.MarkFlagRequired("start-at")
	rootCmd.Flags().StringVarP(&cliOpts.ExportOpts.End, "end-at", "e", "", "The end date in either RFC3339 or -d/m/y shorthand.")
	rootCmd.MarkFlagRequired("end-at")
	rootCmd.Flags().StringVarP(&cliOpts.ExportOpts.Username, "username", "u", "", "The username of the user to export data from.")
	rootCmd.MarkFlagRequired("username")
	rootCmd.Flags().StringVarP(&cliOpts.Format, "format", "f", "raw", "The output format. (raw | json) (Only available on the servings type.)")
	rootCmd.Flags().StringVarP(&cliOpts.OutputFile, "out-file", "o", "", "The file to output the data to. If not provided stdout will be used.")
}

func run(cmd *cobra.Command, args []string) {
	// Prompt for password securely
	fmt.Fprint(os.Stderr, "Enter Cronometer password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Fprintln(os.Stderr) // newline after hidden input
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading password: %v\n", err)
		os.Exit(1)
	}
	cliOpts.ExportOpts.Password = string(passwordBytes)

	cliOpts.ExportOpts.Type = export.ExportType(cliOpts.Type)
	cliOpts.ExportOpts.Format = export.ExportFormat(cliOpts.Format)
	data, err := export.Run(cliOpts.ExportOpts)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if cliOpts.OutputFile != "" {
		if err := os.WriteFile(cliOpts.OutputFile, []byte(data), 0600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	fmt.Println(string(data))

}
