package web_test

import (
	"os"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEveryMessageIsInEnglishAndFrench(t *testing.T) {
	t.Parallel()

	assert.ElementsMatch(t, messageIDs(t, "locales/active.en.toml"), messageIDs(t, "locales/active.fr.toml"))
}

func messageIDs(t *testing.T, file string) []string {
	t.Helper()

	content, err := os.ReadFile(file)
	require.NoError(t, err)

	var messages map[string]string

	require.NoError(t, toml.Unmarshal(content, &messages))

	ids := make([]string, 0, len(messages))
	for id, text := range messages {
		assert.NotEmpty(t, text, id)

		ids = append(ids, id)
	}

	return ids
}
