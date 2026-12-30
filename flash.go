// This file is part of remoteocd.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/arduino/go-paths-helper"

	"github.com/arduino/remoteocd/board"
	"github.com/arduino/remoteocd/feedback"
)

func flash(ctx context.Context, cmder board.Boarder, openOCDRoot string, binaries paths.PathList, configs paths.PathList) error {
	binaryDir, err := cmder.MkTempDir(ctx)
	if err != nil {
		return err
	}
	defer func() {
		// Runs also when ctx is canceled.
		if err := cmder.RemoveAll(context.WithoutCancel(ctx), binaryDir); err != nil {
			feedback.Logf("Failed to remove %s: %v", binaryDir, err)
		}
	}()

	feedback.Logf("Pushing binary: %v", binaries)
	remoteBinaries, err := pushFiles(ctx, cmder, binaryDir, binaries)
	if err != nil {
		return err
	}

	feedback.Logf("Pushing config files: %v", configs)
	remoteConfigs, err := pushFiles(ctx, cmder, binaryDir, configs)
	if err != nil {
		return err
	}

	args := makeOpenOCDCmd(openOCDRoot, remoteBinaries, remoteConfigs)
	feedback.Logf("Running command: %s", strings.Join(args, " "))
	err = cmder.Run(ctx, args...)
	if err != nil {
		return fmt.Errorf("error running OpenOCD: %w", err)
	}

	return nil
}

func pushFiles(ctx context.Context, cmder board.Boarder, binaryDir string, files []*paths.Path) ([]string, error) {
	remoteFiles := make([]string, 0, len(files))
	for _, file := range files {
		destination := path.Join(binaryDir, file.Base())

		if err := cmder.CopyTo(ctx, file.String(), destination); err != nil {
			return nil, err
		}

		remoteFiles = append(remoteFiles, destination)
	}

	return remoteFiles, nil
}

func makeOpenOCDCmd(openOCDRoot string, binaries []string, configs []string) []string {
	args := []string{
		path.Join(openOCDRoot, "bin/openocd"), "-d2",
		"-s", openOCDRoot,
		"-s", path.Join(openOCDRoot, "share/openocd/scripts"),
		"-f", "openocd_gpiod.cfg",
		"-c", "set filename " + tclQuote(binaries[0]), // backward compatibility: first binary is set also as "filename"
	}
	for i, binary := range binaries {
		args = append(args, "-c", fmt.Sprintf("set filename%d %s", i, tclQuote(binary)))
	}
	for _, file := range configs {
		// OpenOCD runs "-f file" as "script {file}".
		args = append(args, "-c", "script "+tclQuote(file))
	}
	return args
}

// tclQuote escapes s as one literal word for the OpenOCD Tcl parser.
func tclQuote(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\$[]{}"; `, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
