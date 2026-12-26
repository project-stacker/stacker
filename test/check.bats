load helpers

@test "stacker check is reasonable priv overlay" {
    require_privilege priv
    stacker check
}

@test "stacker check is reasonable unpriv overlay" {
    require_privilege unpriv

    # if we don't have overlay support, stacker check should fail, otherwise it
    # should succeed
    run sudo -u $SUDO_USER "${ROOT_DIR}/stacker" --debug internal-go testsuite-check-overlay
    if [ "$status" -eq 50 ]; then
        bad_stacker check
    else
        stacker check
    fi
}

@test "stacker check says when newuidmap and newgidmap are missing" {
    require_privilege unpriv

    # a PATH without them is the same as not having them installed
    run sudo -u $SUDO_USER env PATH=/nonexistent "${ROOT_DIR}/stacker" check
    echo "$output"
    [ "$status" -ne 0 ]
    echo "$output" | grep "newuidmap and newgidmap must both be in PATH"
}
