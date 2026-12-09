package llm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"
)

func TestCheckProviderReturnsReply(t *testing.T) {
	transport := newMockTransport(t, []*llms.ContentResponse{
		newTextResponse("  I am Qwen.  "),
	}, nil, nil)
	adapter := newTestAdapter(t, newMockGit(t, &gitStub{}), transport.transport, "")

	result, err := adapter.CheckProvider(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "I am Qwen.", result.Value)
	assert.Equal(t, 1, transport.calls)
}

func TestCheckProviderEmptyResponse(t *testing.T) {
	transport := newMockTransport(t, []*llms.ContentResponse{{}}, nil, nil)
	adapter := newTestAdapter(t, newMockGit(t, &gitStub{}), transport.transport, "")

	_, err := adapter.CheckProvider(context.Background())

	require.Error(t, err)
}
