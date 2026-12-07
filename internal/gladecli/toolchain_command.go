package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/gladehome"
)

func runToolchain(ctx context.Context, args []string, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if help, err := groupHelpRequested(args, w); err != nil || help {
		if err == nil {
			_ = cliui.WriteCommandHelp(w, []string{"toolchain"})
		}
		return err
	}
	switch args[0] {
	case "install":
		return runToolchainInstall(ctx, args[1:], w)
	case "status":
		return runToolchainStatus(args[1:], w)
	default:
		return usageErrorf("unknown toolchain command %q", args[0])
	}
}

func runToolchainInstall(ctx context.Context, args []string, w io.Writer) error {
	if len(args) > 0 && args[0] == "dataweave" {
		return unsupportedCommandError(w, args[1:], fmt.Errorf("DataWeave is unsupported in Glade"))
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	from := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--from":
			value, err := takePathFlagValue(args, &i, "--from requires a path")
			if err != nil {
				return err
			}
			from = value
		case "--json", "-j":
			requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown flag %q", args[i])
		}
	}
	var err error
	if from != "" {
		err = gladehome.InstallFrom(from)
	} else {
		err = gladehome.InstallFromCWD()
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Installed LWC toolchain to %s\n", gladehome.UserShareDir())
	return nil
}

type toolchainStatusJSON struct {
	OK     bool   `json:"ok"`
	Path   string `json:"path"`
	Detail string `json:"detail"`
}

func runToolchainStatus(args []string, w io.Writer) error {
	if len(args) > 0 && args[0] == "dataweave" {
		return unsupportedCommandError(w, args[1:], fmt.Errorf("DataWeave is unsupported in Glade"))
	}
	jsonOut := false
	for _, arg := range args {
		switch arg {
		case "--json", "-j":
			jsonOut = requestJSONOutput(w, true)
		default:
			return usageErrorf("unknown toolchain status argument %q", arg)
		}
	}
	path, ok, detail := gladehome.ToolchainStatus()
	if jsonOut {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(toolchainStatusJSON{OK: ok, Path: path, Detail: detail}); err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("toolchain not ready")
		}
		return nil
	}
	if ok {
		fmt.Fprintf(w, "LWC toolchain: %s (%s)\n", path, detail)
		return nil
	}
	fmt.Fprintf(w, "LWC toolchain: %s (%s)\n", path, detail)
	return fmt.Errorf("toolchain not ready")
}
