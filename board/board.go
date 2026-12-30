// This file is part of remoteocd.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package board

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"sync"
)

type Boarder interface {
	Run(ctx context.Context, args ...string) error
	CopyTo(ctx context.Context, src, dst string) error
	MkTempDir(ctx context.Context) (string, error)
	RemoveAll(ctx context.Context, path string) error
}

var knownBoards = []string{"arduino,imola", "arduino,monza", "arduino"}

var OnBoard = sync.OnceValue(func() bool {
	trimAndLower := func(s []byte) []byte {
		return bytes.ToLower(bytes.Trim(s, " \n\t\r\x00"))
	}

	readFile := func(path string) ([]byte, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return io.ReadAll(f)
	}

	// legacy check for imola
	if buf, err := readFile("/sys/class/dmi/id/product_name"); err == nil {
		return string(trimAndLower(buf)) == "imola"
	}

	if buf, err := readFile("/sys/firmware/devicetree/base/compatible"); err == nil {
		for _, raw := range bytes.Split(buf, []byte{'\x00'}) {
			compatible := string(trimAndLower(raw))

			for _, knownBoard := range knownBoards {
				if strings.HasPrefix(compatible, knownBoard) {
					return true
				}
			}
		}
	}

	return false
})()

// escapeArgs quotes each argument as one literal word for a remote shell.
func escapeArgs(args []string) []string {
	for i, arg := range args {
		args[i] = shellQuote(arg)
	}
	return args
}

// shellQuote quotes s as one literal word for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
