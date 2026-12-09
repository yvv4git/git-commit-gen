package generator

import (
	"fmt"
	"strings"

	"github.com/yvv4git/git-commit-gen/internal/domain"
)

const maxCommitMessageBytes = 4096

func ValidateCommitMessage(message string) error {
	if message == "" {
		return domain.ErrEmptyCommitMessage
	}

	if len(message) > maxCommitMessageBytes {
		return fmt.Errorf("%w: %d > %d bytes",
			domain.ErrCommitMessageTooLong, len(message), maxCommitMessageBytes)
	}

	for offset, r := range message {
		switch {
		case r == 0:
			return fmt.Errorf("%w at byte %d", domain.ErrCommitMessageNUL, offset)
		case r == '\n' || r == '\t':
		case r == 0x1b || (r >= 0x80 && r <= 0x9f):
			return fmt.Errorf("%w at byte %d", domain.ErrCommitMessageANSI, offset)
		case r < 0x20 || r == 0x7f:
			return fmt.Errorf("%w at byte %d", domain.ErrCommitMessageControl, offset)
		}
	}

	for _, line := range strings.Split(message, "\n") {
		if trailer := forbiddenTrailer(line); trailer != "" {
			return fmt.Errorf("%w: %q", domain.ErrForbiddenCommitTrailer, trailer)
		}
	}

	return nil
}

func forbiddenTrailer(line string) string {
	lower := strings.ToLower(strings.TrimSpace(line))
	switch lower {
	case "[skip ci]", "[ci skip]", "[no ci]", "[skip actions]", "[actions skip]":
		return lower
	}

	key, _, ok := strings.Cut(lower, ":")
	if !ok {
		return ""
	}

	switch strings.TrimSpace(key) {
	case "signed-off-by", "co-authored-by":
		return strings.TrimSpace(key)
	default:
		return ""
	}
}
