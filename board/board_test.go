// This file is part of remoteocd.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package board

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestEscapeArgs(t *testing.T) {
	want := []string{
		"/opt/openocd/bin/openocd",
		"set filename0 /tmp/remoteocd/$(echo pwned).bin",
		"/tmp/remoteocd/x;echo${IFS}pwned;.cfg",
		"it's",
		"`echo pwned`",
		`a"b\c`,
		"a|b&c>d",
	}

	// The remote side runs the joined args in a shell: sh must give back each arg unchanged.
	args := escapeArgs(slices.Clone(want))
	out, err := exec.Command("sh", "-c", `printf '%s\n' `+strings.Join(args, " ")).CombinedOutput() //nolint:gosec // the test runs args in sh

	if err != nil {
		t.Fatalf("sh: %v: %s", err, out)
	}
	got := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if !slices.Equal(got, want) {
		t.Errorf("sh got:\n%q\nwant:\n%q", got, want)
	}
}
