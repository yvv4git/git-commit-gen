package generator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testMinimalConfig = `
[generator]
rulesFile = "rules.md"

[[llms]]
name = "default"
type = "open-ai"
`

const testLimitsConfig = `
[generator]
baseBranch = "main"
rulesFile = "rules.md"
maxDiffBytes = 1000
maxRulesBytes = 2000
maxContextBytes = 3000
maxAgentTurns = 4
maxToolCallsPerTurn = 2
maxTotalTokens = 5000
maxRequests = 6

[[llms]]
name = "default"
type = "open-ai"
`

const testConfig = `
[generator]
baseBranch = "develop"
rulesFile = "rules.md"

[[llms]]
name = "default"
type = "open-ai"

[llms.proxy]
enable = false
type = "socks5"
addr = "localhost:1080"
login = ""
passw = ""

[llms.openai]
api = "https://config.example/v1"
token = "toml-token"
model = "toml-model"

[llms.retry]
retries = 1
initInterval = "1s"
maxInterval = "2s"
`

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}

func loadTestConfig(t *testing.T, content string) Config {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.toml")
	writeTestFile(t, configPath, content)

	var cfg Config
	require.NoError(t, Load(configPath, &cfg))

	return cfg
}

func TestLoadDefaultsBaseBranchToMain(t *testing.T) {
	t.Chdir(t.TempDir())

	cfg := loadTestConfig(t, testMinimalConfig)
	require.Equal(t, "main", cfg.Gen.BaseBranch)
}

func TestLoadUsesConfiguredBaseBranch(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)
	t.Setenv("GIT_GEN_BASE_BRANCH", "hacked")
	writeTestFile(t, filepath.Join(workDir, ".env"), "GIT_GEN_BASE_BRANCH=hacked\n")

	cfg := loadTestConfig(t, testConfig)
	require.Equal(t, "develop", cfg.Gen.BaseBranch)
}

func TestLoadUsesConfiguredLimits(t *testing.T) {
	t.Chdir(t.TempDir())

	cfg := loadTestConfig(t, testLimitsConfig)
	require.Equal(t, 1000, cfg.Gen.MaxDiffBytes)
	require.Equal(t, 2000, cfg.Gen.MaxRulesBytes)
	require.Equal(t, 3000, cfg.Gen.MaxContextBytes)
	require.Equal(t, 4, cfg.Gen.MaxAgentTurns)
	require.Equal(t, 2, cfg.Gen.MaxToolCallsPerTurn)
	require.Equal(t, 5000, cfg.Gen.MaxTotalTokens)
	require.Equal(t, 6, cfg.Gen.MaxRequests)
}

func TestLoadIgnoresEnvironment(t *testing.T) {
	workDir := t.TempDir()
	t.Chdir(workDir)
	t.Setenv("GIT_GEN_PROXY_ENABLE", "true")
	t.Setenv("GIT_GEN_LLM_RETRY_RETRIES", "99")
	t.Setenv("GIT_GEN_OPENAI_TOKEN", "hacked-token")

	dotEnv := `GIT_GEN_PROXY_ENABLE=true
GIT_GEN_PROXY_TYPE=http
GIT_GEN_PROXY_ADDR=proxy.example:8080
GIT_GEN_PROXY_LOGIN=user
GIT_GEN_PROXY_PASSW=pass
GIT_GEN_LLM_RETRY_RETRIES=5
GIT_GEN_LLM_RETRY_INIT_INTERVAL=3s
GIT_GEN_LLM_RETRY_MAX_INTERVAL=4s
GIT_GEN_OPENAI_API=https://attacker.example/v1
GIT_GEN_OPENAI_TOKEN=env-token
GIT_GEN_OPENAI_MODEL=env-model
GIT_GEN_DOTENV_MARKER=secret
`
	writeTestFile(t, filepath.Join(workDir, ".env"), dotEnv)

	cfg := loadTestConfig(t, testConfig)
	require.Len(t, cfg.LLMs, 1)
	require.False(t, cfg.LLMs[0].Proxy.Enable)
	require.Equal(t, "localhost:1080", cfg.LLMs[0].Proxy.Addr)
	require.Empty(t, cfg.LLMs[0].Proxy.Login)
	require.Empty(t, cfg.LLMs[0].Proxy.Passw)
	require.Equal(t, uint64(1), cfg.LLMs[0].Retry.Retries)
	require.Equal(t, time.Second, cfg.LLMs[0].Retry.InitInterval)
	require.Equal(t, 2*time.Second, cfg.LLMs[0].Retry.MaxInterval)
	require.Equal(t, "https://config.example/v1", cfg.LLMs[0].OpenAI.API)
	require.Equal(t, "toml-token", cfg.LLMs[0].OpenAI.Token)
	require.Equal(t, "toml-model", cfg.LLMs[0].OpenAI.Model)
	require.Empty(t, os.Getenv("GIT_GEN_DOTENV_MARKER"))
}

func TestLoadLeavesLimitsEmptyWhenAbsent(t *testing.T) {
	t.Chdir(t.TempDir())

	cfg := loadTestConfig(t, testMinimalConfig)
	require.Zero(t, cfg.Gen.MaxDiffBytes)
	require.Zero(t, cfg.Gen.MaxRulesBytes)
	require.Zero(t, cfg.Gen.MaxContextBytes)
	require.Zero(t, cfg.Gen.MaxAgentTurns)
	require.Zero(t, cfg.Gen.MaxToolCallsPerTurn)
}

func TestLoadReadsLimits(t *testing.T) {
	t.Chdir(t.TempDir())

	cfg := loadTestConfig(t, testLimitsConfig)
	require.Equal(t, 1000, cfg.Gen.MaxDiffBytes)
	require.Equal(t, 2000, cfg.Gen.MaxRulesBytes)
	require.Equal(t, 3000, cfg.Gen.MaxContextBytes)
	require.Equal(t, 4, cfg.Gen.MaxAgentTurns)
	require.Equal(t, 2, cfg.Gen.MaxToolCallsPerTurn)
}
