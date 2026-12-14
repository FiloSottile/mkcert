// Copyright 2026 The mkcert Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/pem"
	"os"
	"path/filepath"
	"syscall"
)

var (
	FirefoxProfiles     = []string{os.Getenv("HOME") + "/.mozilla/firefox/*"}
	CertutilInstallHelp = "pkg install nss"
	NSSBrowsers         = "Firefox and/or Chrome/Chromium"
)

func localBase() string {
	if base := os.Getenv("LOCALBASE"); filepath.IsAbs(base) {
		return base
	}
	if base, err := syscall.Sysctl("user.localbase"); err == nil && base != "" {
		return base
	}
	return "/usr/local"
}

func (m *mkcert) systemTrustFilename() string {
	return filepath.Join(localBase(), "share/certs", "mkcert-"+m.caCert.SerialNumber.String()+".pem")
}

func rehash() {
	// sudo normally strips LOCALBASE from the environment.
	out, err := commandWithSudo("env", "LOCALBASE="+localBase(), "certctl", "rehash").CombinedOutput()
	fatalIfCmdErr(err, "certctl rehash", out)
}

func (m *mkcert) installPlatform() bool {
	filename := m.systemTrustFilename()
	out, err := commandWithSudo("mkdir", "-p", filepath.Dir(filename)).CombinedOutput()
	fatalIfCmdErr(err, "mkdir", out)

	cmd := commandWithSudo("tee", filename)
	cmd.Stdin = bytes.NewReader(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: m.caCert.Raw}))
	out, err = cmd.CombinedOutput()
	fatalIfCmdErr(err, "tee", out)

	rehash()
	return true
}

func (m *mkcert) uninstallPlatform() bool {
	out, err := commandWithSudo("rm", "-f", m.systemTrustFilename()).CombinedOutput()
	fatalIfCmdErr(err, "rm", out)

	rehash()
	return true
}
