package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelfUpdateAttestation(t *testing.T) {
	t.Parallel()

	t.Run("should trust the workflow that releases dev-toolkit", func(t *testing.T) {
		t.Parallel()
		// given
		workflow, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "default.yaml"))
		require.NoError(t, err)

		// when
		policy := selfUpdateAttestation()

		// then
		assert.Contains(t, string(workflow), "uses: '"+policy.SignerWorkflow+"@")
	})

	t.Run("should name the first release with attestation.jsonl as major.minor.patch", func(t *testing.T) {
		t.Parallel()
		// given
		release := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

		// when
		policy := selfUpdateAttestation()

		// then
		assert.Regexp(t, release, policy.BundledSince)
	})
}
