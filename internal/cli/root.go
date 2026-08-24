package cli

import (
	"fmt"
	"os"
)

const version = "v0.1.0"

// Execute parses the root command and dispatches to a subcommand.
func Execute() error {
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "help", "--help", "-h":
		printUsage()
		return nil
	case "version", "--version", "-v":
		return runVersion()
	case "chat":
		return runChat(args[1:])
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], usageText())
	}
}

func printUsage() {
	fmt.Print(usageText())
}

func usageText() string {
	return `Kitsune - Pure Go AI Gateway

Usage:
  kitsune <command> [options]

Commands:
  chat       Send a chat request
  version    Print the version
  help       Print this help message

Examples:
  kitsune version
  kitsune chat "hello"
  kitsune chat --model deepseek-chat --stream "hello"
  echo "hello" | kitsune chat
`
}
