package chat_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
)

func TestChatIndexCommandEmbedsTheKnowledge(t *testing.T) {
	client := chatClient(t)
	fakeOllama(client)

	client.Command("chat:index").AssertSuccessful().AssertErrorOutputContains("newly embedded: 6")
}

func TestChatIndexCommandFailsWhenOllamaIsDown(t *testing.T) {
	client := chatClient(t)
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	client.Command("chat:index").AssertExitCode(1).AssertErrorOutputContains("Ollama is not reachable")
}
