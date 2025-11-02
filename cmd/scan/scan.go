package scan

import (
	"fmt"
	"os"

	"github.com/luke-hiiot/firegen/pkg/config"
	"github.com/luke-hiiot/firegen/pkg/i18n"
	"github.com/luke-hiiot/firegen/pkg/scanner"
	"github.com/spf13/cobra"
)

var (
	cwd       string
	configFile string
	verbose   bool
)

var ScanCmd = &cobra.Command{
	Use:   "scan [options]",
	Short: i18n.GetLocalizedString("preview what will be generated", "预览将要生成的内容"),
	Long: i18n.GetLocalizedString("scan the codebase and preview what will be generated", "扫描代码库并预览将要生成的内容"),
	RunE: handleScan,
}

func handleScan(cmd *cobra.Command, args []string) error {
	// Set working directory
	if cwd != "" {
		if err := os.Chdir(cwd); err != nil {
			return fmt.Errorf("failed to change directory: %w", err)
		}
	}

	// Load configuration
	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create scanner
	s := scanner.NewScanner(cfg)

	// Scan for providers
	providers, err := s.ScanProviders(cfg.Paths.ScanDirs)
	if err != nil {
		return fmt.Errorf("failed to scan providers: %w", err)
	}

	fmt.Printf("Scan Results:\n")
	fmt.Printf("  • Found %d provider functions\n", len(providers))
	for _, provider := range providers {
		fmt.Printf("    - %s.%s\n", provider.Package, provider.FunctionName)
		if verbose {
			fmt.Printf("      File: %s\n", provider.FilePath)
			fmt.Printf("      Return: %s\n", provider.ReturnType)
		}
	}

	return nil
}

func init() {
	ScanCmd.Flags().StringVarP(&cwd, "cwd", "c", "", "the working directory. defaults to the current directory")
	ScanCmd.Flags().StringVar(&configFile, "config", "", "path to configuration file")
	ScanCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show detailed information")
}