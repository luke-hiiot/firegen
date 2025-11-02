package cmd

import (
	"github.com/luke-hiiot/firegen/cmd/clean"
	"github.com/luke-hiiot/firegen/cmd/generate"
	"github.com/luke-hiiot/firegen/cmd/scan"
	"github.com/luke-hiiot/firegen/pkg/i18n"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "firegen [options] [command]",
	Short: i18n.GetLocalizedString("generate boilerplate code for Go applications", "为 Go 应用程序生成样板代码"),
	Long: i18n.GetLocalizedString(
		`firegen generates boilerplate code for Go applications by scanning
source code for provider functions and handlers.

Commands:
  generate, gen, g    generate boilerplate code
  scan, s             preview what will be generated  
  clean, c            remove generated files`,
		`firegen 通过扫描源代码中的提供者函数和处理器，
为 Go 应用程序生成样板代码。

命令:
  generate, gen, g    生成样板代码
  scan, s             预览将要生成的内容
  clean, c            删除生成的文件`),
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Add main commands with aliases
	generate.GenerateCmd.Aliases = []string{"gen", "g"}
	rootCmd.AddCommand(generate.GenerateCmd)
	
	scan.ScanCmd.Aliases = []string{"s"}
	rootCmd.AddCommand(scan.ScanCmd)
	
	clean.CleanCmd.Aliases = []string{"c"}
	rootCmd.AddCommand(clean.CleanCmd)
	
	// Set custom templates for Chinese localization
	if i18n.IsChineseSystem {
		rootCmd.SetUsageTemplate(usageTemplateZh())
		rootCmd.SetHelpTemplate(helpTemplateZh())
	}
}

func usageTemplateZh() string {
	return `用法: {{.UseLine}}

{{if .HasAvailableSubCommands}}
可用命令:
{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}
{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}
选项:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}
全局选项:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}
其他帮助命令:
{{range .Commands}}{{if .IsHelpCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}
{{end}}{{end}}{{end}}{{if .HasSubCommands}}
使用 "{{.CommandPath}} [command] --help" 获取更多关于命令的信息。{{end}}
`
}

func helpTemplateZh() string {
	return `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`
}