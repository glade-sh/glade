//go:build !unix

package compile

import "os/exec"

func configureCompilerCancellation(*exec.Cmd) {}
