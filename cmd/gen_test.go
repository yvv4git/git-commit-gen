package commands

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenFlagsParseBaseBranch(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "default", args: nil, want: ""},
		{name: "long flag", args: []string{"--base-branch", "develop"}, want: "develop"},
		{name: "short flag", args: []string{"-b", "feature"}, want: "feature"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := SetupGenCommand()
			require.NoError(t, cmd.ParseFlags(tt.args))

			var flags genFlags
			require.NoError(t, flags.parse(cmd))
			require.Equal(t, tt.want, flags.baseBranch)
		})
	}
}
