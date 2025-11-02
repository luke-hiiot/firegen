package generate

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/luke-hiiot/firegen/pkg/config"
	"github.com/luke-hiiot/firegen/pkg/i18n"
	"github.com/luke-hiiot/firegen/pkg/scanner"
	"github.com/spf13/cobra"
)

var (
	yes       bool
	overwrite bool
	cwd       string
	silent    bool
	configFile string
)

var GenerateCmd = &cobra.Command{
	Use:   "generate [options]",
	Short: i18n.GetLocalizedString("generate boilerplate code", "生成样板代码"),
	Long: i18n.GetLocalizedString("generate boilerplate code from your annotated Go files", "从带注解的 Go 文件生成样板代码"),
	RunE: handleGenerate,
}

func handleGenerate(cmd *cobra.Command, args []string) error {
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

	if len(providers) == 0 {
		if !silent {
			fmt.Println("No provider functions found")
		}
		return nil
	}

	if !silent {
		fmt.Printf("Found %d providers\n", len(providers))
		for _, provider := range providers {
			fmt.Printf("  - %s.%s\n", provider.Package, provider.FunctionName)
		}
	}

	// TODO: Generate actual code
	outputPath := filepath.Join(cfg.Paths.OutputDir, cfg.Generation.Dependencies.OutputFile)
	if !silent {
		fmt.Printf("Would generate: %s\n", outputPath)
	}

	return nil
}

func init() {
	GenerateCmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip confirmation prompt")
	GenerateCmd.Flags().BoolVarP(&overwrite, "overwrite", "o", false, "overwrite existing files")
	GenerateCmd.Flags().StringVarP(&cwd, "cwd", "c", "", "the working directory. defaults to the current directory")
	GenerateCmd.Flags().BoolVarP(&silent, "silent", "s", false, "mute output")
	GenerateCmd.Flags().StringVar(&configFile, "config", "", "path to configuration file")
}