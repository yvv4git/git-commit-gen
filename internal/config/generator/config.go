package generator

import (
	"github.com/yvv4git/git-commit-gen/internal/config"
)

const defaultBaseBranch = "main"

type Config struct {
	Log  config.Log  `toml:"log"`
	Gen  Generator   `toml:"generator"`
	LLMs config.LLMs `toml:"llms"`
}

// +LLM10:2025 Unbounded Consumption
// +ASI08:2026 Cascading Failures
// +T4 Resource Overload
type Generator struct {
	BaseBranch          string `toml:"baseBranch"`
	RulesFile           string `toml:"rulesFile"`
	MaxDiffBytes        int    `toml:"maxDiffBytes"`
	MaxRulesBytes       int    `toml:"maxRulesBytes"`
	MaxContextBytes     int    `toml:"maxContextBytes"`
	MaxAgentTurns       int    `toml:"maxAgentTurns"`
	MaxToolCallsPerTurn int    `toml:"maxToolCallsPerTurn"`
	MaxTotalTokens      int    `toml:"maxTotalTokens"`
	MaxRequests         int    `toml:"maxRequests"`
}

func Load(path string, cfg *Config) error {
	if err := config.Load(path, cfg); err != nil {
		return err
	}

	if cfg.Gen.BaseBranch == "" {
		cfg.Gen.BaseBranch = defaultBaseBranch
	}

	return nil
}
