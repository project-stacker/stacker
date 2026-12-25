package idmap

import (
	"os"
	"os/user"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

const missingBinaries = "newuidmap and newgidmap must both be in PATH (on Debian/Ubuntu, install the uidmap package)"

func TestResolveIdmapSetMissingBinaries(t *testing.T) {
	assert := assert.New(t)

	// stacker needs both of these to map ids, so without them the error
	// has to say so instead of blaming /etc/sub{u,g}id.
	t.Setenv("PATH", t.TempDir())

	u := &user.User{Username: "nobody", Uid: "65534", Gid: "65534"}

	_, err := resolveIdmapSet(u)
	assert.EqualError(err, missingBinaries)
}

func TestSubidUnsupportedReason(t *testing.T) {
	assert := assert.New(t)

	dir := t.TempDir()
	t.Setenv("PATH", dir)

	write := func(name string, mode os.FileMode) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatalf("couldn't write %s: %s", name, err)
		}
	}

	subuid := filepath.Join(dir, "subuid")
	subgid := filepath.Join(dir, "subgid")

	// one binary without the other is the same as none
	write("newuidmap", 0755)
	assert.EqualError(subidUnsupportedReason(subuid, subgid), missingBinaries)

	write("newgidmap", 0755)
	assert.EqualError(subidUnsupportedReason(subuid, subgid), subuid+" and "+subgid+" not found")

	write("subuid", 0644)
	assert.EqualError(subidUnsupportedReason(subuid, subgid), subgid+" not found")

	write("subgid", 0644)
	assert.NoError(subidUnsupportedReason(subuid, subgid))
}
