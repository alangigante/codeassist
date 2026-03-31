package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aland/codeassist/config"
	"github.com/aland/codeassist/engine"
	"github.com/aland/codeassist/project"
	"github.com/aland/codeassist/tools"
	"github.com/aland/codeassist/tui"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "codeassist",
		Short: "Offline AI code assistant powered by local LLMs",
		RunE:  runAssistant,
	}

	rootCmd.Flags().String("model", "", "Model name (e.g. qwen2.5-coder:7b)")
	rootCmd.Flags().String("url", "", "Ollama API base URL")
	rootCmd.Flags().Int("context", 0, "Context window size")
	rootCmd.Flags().Float64("temperature", 0, "Sampling temperature")

	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()
			fmt.Printf("Model:       %s\n", cfg.Model)
			fmt.Printf("Base URL:    %s\n", cfg.BaseURL)
			fmt.Printf("Context:     %d\n", cfg.NumCtx)
			fmt.Printf("Temperature: %.2f\n", cfg.Temperature)
			return nil
		},
	}

	rootCmd.AddCommand(configCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runAssistant(cmd *cobra.Command, args []string) error {
	cfg := config.Load()

	if v, _ := cmd.Flags().GetString("model"); v != "" {
		cfg.Model = v
	}
	if v, _ := cmd.Flags().GetString("url"); v != "" {
		cfg.BaseURL = v
	}
	if v, _ := cmd.Flags().GetInt("context"); v > 0 {
		cfg.NumCtx = v
	}
	if v, _ := cmd.Flags().GetFloat64("temperature"); v > 0 {
		cfg.Temperature = v
	}

	eng := engine.New(engine.Options{
		BaseURL:     cfg.BaseURL,
		Model:       cfg.Model,
		Temperature: cfg.Temperature,
		TopP:        cfg.TopP,
		TopK:        cfg.TopK,
		NumCtx:      cfg.NumCtx,
		NumPredict:  cfg.NumPredict,
	})

	// Check Ollama is running
	if err := eng.Ping(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n\n", err)
		fmt.Fprintf(os.Stderr, "Start Ollama first:\n  ollama serve\n\nThen pull a model:\n  ollama pull %s\n", cfg.Model)
		return err
	}

	// Detect project
	workDir, _ := os.Getwd()
	proj := project.Detect(workDir)

	// Create tool registry
	registry := tools.NewRegistry()
	tools.RegisterAll(registry, proj.Root)

	// Run TUI
	return tui.Run(eng, registry, proj)
}
