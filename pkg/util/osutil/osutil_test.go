package osutil

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRealEnv(t *testing.T) {
	// testing here is obviously not parallel since we do need to access real
	// environment variables from the os

	const key = "MEREKETENGUE"
	const value = "IS ALIVE"

	assert.Equal(t, os.Getenv(key), RealEnv{}.Getenv(key))
	assert.NoError(t, RealEnv{}.Setenv(key, value))
	assert.Equal(t, value, RealEnv{}.Getenv(key))
	assert.Equal(t, value, os.Getenv(key))
}

func TestMapEnv(t *testing.T) {
	t.Parallel()

	const key = "THE_THING"
	const value = "IS ALIVE"

	e := MapEnv{}
	assert.Empty(t, e.Getenv(key))
	assert.Len(t, e, 0)
	assert.NoError(t, e.Setenv(key, value))
	assert.Equal(t, value, e.Getenv(key))
	assert.Len(t, e, 1)
}

func TestRealEnv_LookupEnv(t *testing.T) {
	const setKey = "MEREKETENGUE_LOOKUP_SET"
	const unsetKey = "MEREKETENGUE_LOOKUP_UNSET"

	assert.NoError(t, RealEnv{}.Setenv(setKey, ""))

	v, ok := RealEnv{}.LookupEnv(setKey)
	wantV, wantOk := os.LookupEnv(setKey)
	assert.Equal(t, wantV, v)
	assert.Equal(t, wantOk, ok)
	assert.True(t, ok)

	v, ok = RealEnv{}.LookupEnv(unsetKey)
	wantV, wantOk = os.LookupEnv(unsetKey)
	assert.Equal(t, wantV, v)
	assert.Equal(t, wantOk, ok)
	assert.False(t, ok)
}

func TestMapEnv_LookupEnv(t *testing.T) {
	t.Parallel()

	e := MapEnv{"A": ""}

	v, ok := e.LookupEnv("A")
	assert.Equal(t, "", v)
	assert.True(t, ok)

	v, ok = e.LookupEnv("B")
	assert.Equal(t, "", v)
	assert.False(t, ok)
}
