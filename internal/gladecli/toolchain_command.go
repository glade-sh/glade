package gladecli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/glade-sh/glade/internal/cliui"
	"github.com/glade-sh/glade/internal/flagparse"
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
		return runDataWeaveToolchainInstall(ctx, args[1:], w)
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
		return runDataWeaveToolchainStatus(args[1:], w)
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

func runDataWeaveToolchainInstall(ctx context.Context, args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade toolchain install dataweave").
		String("engine-from", "").
		Bool("json", "j").
		Bool("help", "h").
		Parse(args)
	if err != nil {
		return err
	}
	jsonOut := requestJSONOutput(w, parsed.Bool("json"))
	if parsed.Bool("help") {
		_, err := fmt.Fprintln(w, "Usage: glade toolchain install dataweave [--engine-from <executable-or-directory>] [--json]")
		return err
	}
	engineFrom := parsed.String("engine-from")
	var status gladehome.DataWeaveToolchainStatus
	if len(parsed.Strings("engine-from")) != 0 {
		if strings.TrimSpace(engineFrom) == "" || strings.HasPrefix(engineFrom, "--") {
			return usageErrorf("--engine-from requires a DataWeave executable or directory")
		}
		status, err = gladehome.InstallDataWeaveFrom(ctx, engineFrom)
	} else {
		status, err = gladehome.InstallDataWeave(ctx)
	}
	if err != nil {
		return err
	}
	if jsonOut {
		return json.NewEncoder(w).Encode(status)
	}
	_, err = fmt.Fprintf(w, "Installed DataWeave %s toolchain to %s\n", status.EngineVersion, status.Path)
	return err
}

func runDataWeaveToolchainStatus(args []string, w io.Writer) error {
	parsed, err := flagparse.New("glade toolchain status dataweave").
		Bool("json", "j").
		Bool("help", "h").
		Parse(args)
	if err != nil {
		return err
	}
	jsonOut := requestJSONOutput(w, parsed.Bool("json"))
	if parsed.Bool("help") {
		_, err := fmt.Fprintln(w, "Usage: glade toolchain status dataweave [--json]")
		return err
	}
	status := gladehome.DataWeaveStatus()
	if jsonOut {
		if err := json.NewEncoder(w).Encode(status); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "DataWeave toolchain: %s (%s)\n", status.Path, status.Detail); err != nil {
			return err
		}
	}
	if !status.OK {
		return fmt.Errorf("DataWeave toolchain not ready")
	}
	return nil
}
