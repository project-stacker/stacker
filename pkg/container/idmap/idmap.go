package idmap

import (
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"strings"

	"github.com/lxc/incus/v7/shared/idmap"
	"github.com/pkg/errors"
)

func ResolveCurrentIdmapSet() (*idmap.Set, error) {
	currentUser, err := user.Current()
	if err != nil {
		return nil, errors.Wrapf(err, "couldn't resolve current user")
	}
	return resolveIdmapSet(currentUser)
}

// subidUnsupportedReason says why idmap.NewSetFromSystem returned
// ErrSubidUnsupported. It does that when newuidmap or newgidmap is not in
// PATH, or when /etc/subuid or /etc/subgid does not exist.
func subidUnsupportedReason(subuid, subgid string) error {
	for _, bin := range []string{"newuidmap", "newgidmap"} {
		if path, _ := exec.LookPath(bin); path == "" {
			return errors.Errorf("newuidmap and newgidmap must both be in PATH (on Debian/Ubuntu, install the uidmap package)")
		}
	}

	missing := []string{}
	for _, file := range []string{subuid, subgid} {
		if _, err := os.Lstat(file); os.IsNotExist(err) {
			missing = append(missing, file)
		}
	}
	if len(missing) > 0 {
		return errors.Errorf("%s not found", strings.Join(missing, " and "))
	}

	return nil
}

func resolveIdmapSet(user *user.User) (*idmap.Set, error) {
	idmapSet, err := idmap.NewSetFromSystem(user.Username)
	if err != nil {
		if errors.Is(err, idmap.ErrSubidUnsupported) {
			if reason := subidUnsupportedReason("/etc/subuid", "/etc/subgid"); reason != nil {
				return nil, reason
			}
		}
		return nil, errors.Wrapf(err, "failed parsing /etc/sub{u,g}idmap")
	}

	if idmapSet != nil {
		/* Let's make our current user the root user in the ns, so that when
		 * stacker emits files, it does them as the right user.
		 */
		uid, err := strconv.Atoi(user.Uid)
		if err != nil {
			return nil, errors.Wrapf(err, "couldn't decode uid")
		}

		gid, err := strconv.Atoi(user.Gid)
		if err != nil {
			return nil, errors.Wrapf(err, "couldn't decode gid")
		}
		hostMap := []idmap.Entry{
			idmap.Entry{
				IsUID:    true,
				HostID:   int64(uid),
				NSID:     0,
				MapRange: 1,
			},
			idmap.Entry{
				IsGID:    true,
				HostID:   int64(gid),
				NSID:     0,
				MapRange: 1,
			},
		}

		for _, hm := range hostMap {
			err := idmapSet.AddSafe(hm)
			if err != nil {
				return nil, errors.Wrapf(err, "failed adding idmap entry: %v", hm)
			}
		}
	}

	return idmapSet, nil
}
