// This file is part of remoteocd.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"slices"
	"testing"
)

func TestMakeOpenOCDCmd(t *testing.T) {
	binaries := []string{"/tmp/remoteocd/x;[reboot] $a.bin", "/tmp/remoteocd/a.bin"}
	configs := []string{`/tmp/remoteocd/b} {c"d\.cfg`}

	want := []string{
		"/opt/openocd/bin/openocd", "-d2",
		"-s", "/opt/openocd",
		"-s", "/opt/openocd/share/openocd/scripts",
		"-f", "openocd_gpiod.cfg",
		"-c", `set filename /tmp/remoteocd/x\;\[reboot\]\ \$a.bin`,
		"-c", `set filename0 /tmp/remoteocd/x\;\[reboot\]\ \$a.bin`,
		"-c", "set filename1 /tmp/remoteocd/a.bin",
		"-c", `script /tmp/remoteocd/b\}\ \{c\"d\\.cfg`,
	}
	if got := makeOpenOCDCmd("/opt/openocd", binaries, configs); !slices.Equal(got, want) {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}
