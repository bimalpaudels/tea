package main

import (
	"fmt"
	"os"

	"github.com/pikachu/tea/internal/config"
	"github.com/pikachu/tea/internal/run"
	"github.com/spf13/cobra"
)

func main() {
	var runPort int
	rootCmd := &cobra.Command{
		Use:   "tea [app-name]",
		Short: "Tea: Project manager and reverse proxy",
		Long:  `A tiny Go CLI: project manager, reverse proxy, and tunnel in one. Port is auto-assigned so 'tea myapp' never hits "port already in use".`,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.LoadConfig()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
				os.Exit(1)
			}

			// 1. If an argument is provided, try to run the app by name
			if len(args) > 0 {
				appName := args[0]
				if app, ok := cfg.GetApp(appName); ok {
					run.RunApp(app, runPort)
					return
				}
				fmt.Fprintf(os.Stderr, "App '%s' not found.\n", appName)
				os.Exit(1)
			}

			// 2. If no arguments, try to run the app matching the current directory
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
				os.Exit(1)
			}

			for _, app := range cfg.Apps {
				if app.Path == cwd {
					run.RunApp(app, runPort)
					return
				}
			}

			fmt.Println("No app registered for this directory. Run 'tea list' to see registered apps.")
			cmd.Help()
		},
	}
	rootCmd.Flags().IntVar(&runPort, "port", 0, "Prefer this port (0 = auto-assign a free port)")

	var registerPort int
	registerCmd := &cobra.Command{
		Use:   "register <name> <command>",
		Short: "Register a new app",
		Long:  "Stores name → (path, command). Optional --port is a preferred port; at run time tea auto-assigns a free port and sets PORT (and VITE_PORT, etc.) so the dev server never conflicts.",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			name := args[0]
			command := args[1]
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error getting current directory: %v\n", err)
				os.Exit(1)
			}

			cfg, err := config.LoadConfig()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
				os.Exit(1)
			}

			cfg.AddApp(name, cwd, command, registerPort)
			if err := config.SaveConfig(cfg); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
				os.Exit(1)
			}
			if registerPort != 0 {
				fmt.Printf("Registered '%s' to '%s' with command '%s' (preferred port %d)\n", name, cwd, command, registerPort)
			} else {
				fmt.Printf("Registered '%s' to '%s' with command '%s'\n", name, cwd, command)
			}
		},
	}
	registerCmd.Flags().IntVar(&registerPort, "port", 0, "Preferred port (0 = auto-assign a free port each run)")

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all registered apps",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.LoadConfig()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
				os.Exit(1)
			}

			if len(cfg.Apps) == 0 {
				fmt.Println("No apps registered.")
				return
			}

			fmt.Println("Registered apps:")
			for _, app := range cfg.Apps {
				fmt.Printf("  %s -> %s (%s)\n", app.Name, app.Path, app.Command)
			}
		},
	}

	removeCmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a registered app",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			name := args[0]
			cfg, err := config.LoadConfig()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
				os.Exit(1)
			}

			if _, ok := cfg.GetApp(name); !ok {
				fmt.Fprintf(os.Stderr, "App '%s' not found.\n", name)
				os.Exit(1)
			}

			cfg.RemoveApp(name)
			if err := config.SaveConfig(cfg); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Removed app '%s'\n", name)
		},
	}

	rootCmd.AddCommand(registerCmd, listCmd, removeCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
