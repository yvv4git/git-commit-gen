# OWASP control status

Status values: `implemented`, `partial`, `missing`.
Evidence references source files with `+`/`-` markers and related tests when they exist.

## OWASP Top 10 for LLM Applications 2025

| Status | ID | Requirement | Evidence |
| --- | --- | --- | --- |
| partial | LLM01:2025 | Prompt Injection | `internal/adaptors/llm/prompt.go:3` (+), `internal/adaptors/llm/openai.go:282` (-); `internal/adaptors/llm/openai_test.go:383,389` |
| partial | LLM02:2025 | Sensitive Information Disclosure | `internal/adaptors/llm/redact.go:27` (+), `internal/infra/llm.go:88` (+), `internal/adaptors/fs/fs.go:28` (+); `internal/adaptors/llm/openai_test.go:764,787` |
| partial | LLM03:2025 | Supply Chain | `internal/infra/llm.go:165` (+); no dependency/vuln scan test in this repo |
| partial | LLM04:2025 | Data and Model Poisoning | `internal/adaptors/llm/openai.go:283` (- CWD rules trusted); no data-poisoning test |
| partial | LLM05:2025 | Improper Output Handling | `internal/adaptors/git/command.go:45` (+), commit message validation in `internal/adaptors/llm/openai.go`; `internal/adaptors/llm/openai_test.go:555,580` |
| partial | LLM06:2025 | Excessive Agency | `internal/core/generator/generator.go:25` (+), `cmd/gen.go:12` (- opt-in dry-run); `internal/adaptors/llm/openai_test.go:334` |
| partial | LLM07:2025 | System Prompt Leakage | `internal/adaptors/llm/openai.go:284,302` (-/+), `internal/adaptors/fs/fs.go:29` (+); no leakage test |
| missing | LLM08:2025 | Vector and Embedding Weaknesses | No vectors/embeddings/RAG components |
| partial | LLM09:2025 | Misinformation | `internal/adaptors/llm/openai.go` verify flow (+), `-` no semantic diff check; `internal/adaptors/llm/openai_test.go:629,643,658` |
| partial | LLM10:2025 | Unbounded Consumption | `internal/config/generator/config.go:15,18` (+/-), limits in `internal/adaptors/llm/openai.go:209,313`; `internal/adaptors/llm/openai_test.go:430,448,459,473,535` |

## OWASP Top 10 for Agentic Applications 2026 / Agentic Security Initiative

| Status | ID | Requirement | Evidence |
| --- | --- | --- | --- |
| partial | ASI01:2026 | Agent Goal Hijack | `internal/adaptors/llm/prompt.go:4` (+), `internal/adaptors/llm/openai.go:285` (-); `internal/adaptors/llm/openai_test.go:383,389` |
| partial | ASI02:2026 | Tool Misuse and Exploitation | `internal/core/generator/generator.go:26` (+), tool allowlist in `internal/adaptors/llm/openai.go`; `internal/adaptors/llm/openai_test.go:733` |
| partial | ASI03:2026 | Identity and Privilege Abuse | `internal/infra/llm.go:62` (-), `internal/adaptors/git/git.go:250,304` (- no CAS/identity); no identity test |
| partial | ASI04:2026 | Agentic Supply Chain Vulnerabilities | `internal/infra/llm.go:89,166` (+); no dependency/vuln scan test in this repo |
| partial | ASI05:2026 | Unexpected Code Execution (RCE) | `internal/adaptors/git/command.go:44` (+), `internal/adaptors/git/git.go:261` (+); no dedicated RCE regression test |
| partial | ASI06:2026 | Memory & Context Poisoning | `internal/adaptors/llm/openai.go:286,303,314` (-/+); `internal/adaptors/llm/openai_test.go:389,473` |
| missing | ASI07:2026 | Insecure Inter-Agent Communication | Single-agent local flow, no inter-agent communication |
| partial | ASI08:2026 | Cascading Failures | `internal/infra/log.go:11` (+), `internal/config/generator/config.go:16` (+), retries/limits/timeouts in code; `internal/adaptors/llm/openai_test.go:490,505` |
| partial | ASI09:2026 | Human-Agent Trust Exploitation | `cmd/gen.go:13` (- opt-in dry-run only); `internal/adaptors/llm/openai_test.go:334` |
| partial | ASI10:2026 | Rogue Agents | `internal/adaptors/llm/prompt.go:5` (+), constrained toolset; `internal/adaptors/llm/openai_test.go:733` |

## OWASP Agentic AI: Threats and Mitigations v1.1

| Status | ID | Requirement | Evidence |
| --- | --- | --- | --- |
| partial | T1 | Memory Poisoning | `internal/adaptors/llm/openai.go:304` (+); `internal/adaptors/llm/openai_test.go:389` |
| partial | T2 | Tool Misuse | `internal/core/generator/generator.go:27` (+), `internal/adaptors/llm/openai.go:448` (+); `internal/adaptors/llm/openai_test.go:535,733` |
| partial | T3 | Privilege Compromise | `internal/core/generator/generator.go:28` (+), `internal/adaptors/git/git.go:106` (+), `internal/adaptors/fs/fs.go:83` (+); no privilege escalation test |
| partial | T4 | Resource Overload | `internal/config/generator/config.go:17` (+), `internal/adaptors/git/command.go:32` (+), limits in LLM; `internal/adaptors/llm/openai_test.go:430,448,459,473,535` |
| partial | T5 | Cascading Hallucination Attacks | `internal/adaptors/llm/openai.go` verify markers (+), no semantic diff check (-); `internal/adaptors/llm/openai_test.go:658` |
| partial | T6 | Intent Breaking & Goal Manipulation | `internal/adaptors/llm/prompt.go:6` (+); `internal/adaptors/llm/openai_test.go:383,389` |
| partial | T7 | Misaligned & Deceptive Behaviors | `internal/adaptors/llm/openai.go` verify markers (+); `internal/adaptors/llm/openai_test.go:598,614,629,643,658` |
| partial | T8 | Repudiation & Untraceability | `internal/infra/log.go:12` (+), backup ref in git flow; no per-run signed audit log (-) |
| partial | T9 | Identity Spoofing & Impersonation | `internal/adaptors/git/git.go:320` (+ signing path check); no signing isolation/CAS test |
| partial | T10 | Overwhelming Human in the Loop | `cmd/gen.go:14` (- opt-in dry-run only); `internal/adaptors/llm/openai_test.go:334` |
| partial | T11 | Unexpected RCE and Code Attacks | `internal/adaptors/git/command.go:46` (+), `internal/adaptors/git/git.go:262` (+); no dedicated RCE regression test |
| missing | T12 | Agent Communication Poisoning | No agent-to-agent communication channel |
| missing | T13 | Rogue Agents in Multi-Agent Systems | Single-agent system |
| missing | T14 | Human Attacks on Multi-Agent Systems | No multi-agent/human-multi-agent surface |
| partial | T15 | Human Manipulation | `internal/adaptors/llm/redact.go:28` (+), output validation; `internal/adaptors/llm/openai_test.go:764,555` |
| missing | T16 | Insecure Inter-Agent Protocol Abuse | No inter-agent protocol |
| partial | T17 | Supply Chain Compromise | `internal/infra/llm.go:90,167` (+); no dependency/vuln scan test in this repo |
