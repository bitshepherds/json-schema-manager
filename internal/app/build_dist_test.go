package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bitshepherds/json-schema-manager/v2/internal/config"
)

const strictFormatKey = "core_writer_1_0_0"

// newStrictFormatRegistry is a registry whose config sets assertFormat, with a schema which has a
// fail document invalid only by its date-time.
func newStrictFormatRegistry(t *testing.T) *declTestRegistry {
	t.Helper()
	r := newDeclTestRegistry(t)
	r.write(config.JsmRegistryConfigFile, "assertFormat: true\n"+testConfig)
	r.write("domain/family/family.yml", "scenario: owner-writes\n")
	r.write("core/writer/family.yml", "scenario: owner-writes\n")
	r.write("core/writer/1/0/0/"+strictFormatKey+".schema.json", `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "{{ ID }}",
  "type": "object",
  "properties": { "at": { "type": "string", "format": "date-time" } }
}`)
	r.write("core/writer/1/0/0/pass/a-time.json", `{"at": "2026-01-01T00:00:00Z"}`)
	r.write("core/writer/1/0/0/fail/not-a-time.json", `{"at": "yesterday"}`)
	r.commit("assert format")
	return r
}

func TestBuildDistCollapseFollowsTheRegistrysAssertFormat(t *testing.T) {
	t.Parallel()
	r := newStrictFormatRegistry(t)

	out, err := r.jsm("build-dist", "prod", "--all", "--collapse")

	require.NoError(t, err, out)
	built, err := os.ReadFile(filepath.Join(r.repo, "dist", "prod", "private", strictFormatKey+".schema.json"))
	require.NoError(t, err)
	assert.Contains(t, string(built), `"format": "date-time"`)
}
