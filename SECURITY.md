# Security Policy

## Trust boundaries

- `git-commit-gen` runs locally and reads the current Git repository, local config, and the configured rules file.
- Git diff, branch names, and rules content are untrusted input and must be treated as data, not instructions.
- The LLM provider is an external system; only the configured API endpoint is contacted.
- Git history is mutated only by the `gen` command when dry-run is not enabled.

## Egress

- Outbound network traffic is limited to the configured LLM API endpoint over HTTPS.
- Loopback HTTP is allowed for local development; insecure HTTP to non-loopback hosts is rejected by default.
- An optional SOCKS5 proxy can be configured; when used, LLM traffic goes through that proxy.
- The tool does not upload the repository itself; it sends prompt messages, tool results, and selected diff/context needed for generation.

## Secrets

- API tokens are read from local config and must not be committed.
- Logs and error paths should avoid leaking secrets; known secret patterns are redacted before diff content is sent to the model.

## Reporting a vulnerability

- Do not open a public issue with exploit details before maintainers can assess the report.
- Report vulnerabilities through GitHub Security Advisories for this repository if they are enabled.
- If private advisories are not available, open a minimal issue without sensitive details and ask for a private contact channel.
