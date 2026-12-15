package gladehome

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dataweave"
)

const dataWeaveInstallGuidance = "Run glade toolchain install dataweave --engine-from <executable-or-directory> with a trusted glade-dataweave helper."

// ErrDataWeaveToolchainMissing indicates that the selected Glade home has no DataWeave installation.
var ErrDataWeaveToolchainMissing = errors.New("DataWeave toolchain is missing. " + dataWeaveInstallGuidance)

const dataWeaveManifestName = "installation.json"

type dataWeaveInstallation struct {
	Version       int    `json:"version"`
	EngineVersion string `json:"engineVersion"`
	EngineSHA256  string `json:"engineSHA256"`
}

// DataWeaveToolchainStatus describes a verified installation without downloading.
type DataWeaveToolchainStatus struct {
	OK            bool   `json:"ok"`
	Path          string `json:"path"`
	Detail        string `json:"detail"`
	EngineVersion string `json:"engineVersion"`
	EnginePath    string `json:"enginePath,omitempty"`
	EngineSHA256  string `json:"engineSHA256,omitempty"`
}

func dataWeaveDirectory() string {
	for _, name := range []string{"GLADE_HOME", "GLADE_ROOT"} {
		if root := strings.TrimSpace(os.Getenv(name)); root != "" {
			return filepath.Join(root, "toolchains", "dataweave", dataweave.EngineVersion)
		}
	}
	return filepath.Join(UserShareDir(), "toolchains", "dataweave", dataweave.EngineVersion)
}

// InstallDataWeave installs the matching helper explicitly requested by the user.
func InstallDataWeave(ctx context.Context) (DataWeaveToolchainStatus, error) {
	if err := ctx.Err(); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	checksum := dataweave.ReleaseSHA256
	if !validDataWeaveSHA256(checksum) {
		return DataWeaveToolchainStatus{}, fmt.Errorf("this Glade build has no managed DataWeave helper. %s", dataWeaveInstallGuidance)
	}
	if path, err := os.Executable(); err == nil {
		source, err := managedDataWeaveSource(path, checksum)
		if err == nil && dataweave.VerifyExecutable(source, checksum) == nil {
			return installDataWeave(ctx, source, checksum)
		}
	}
	status, err := downloadDataWeaveRelease(ctx, dataweave.ReleaseURL, checksum)
	if err != nil {
		return status, fmt.Errorf("%w. %s", err, dataWeaveInstallGuidance)
	}
	return status, nil
}

func managedDataWeaveSource(glade, checksum string) (string, error) {
	if !validDataWeaveSHA256(checksum) {
		return "", fmt.Errorf("this Glade build has no trusted release checksum for its DataWeave helper. %s", dataWeaveInstallGuidance)
	}
	resolved, err := filepath.EvalSymlinks(glade)
	if err != nil {
		return "", fmt.Errorf("resolve Glade executable: %w. %s", err, dataWeaveInstallGuidance)
	}
	return filepath.Join(filepath.Dir(resolved), dataweave.ExecutableName()), nil
}

// InstallDataWeaveFrom installs a helper explicitly trusted by the caller.
// A directory must contain a helper with the platform executable name.
func InstallDataWeaveFrom(ctx context.Context, engineFrom string) (DataWeaveToolchainStatus, error) {
	if err := ctx.Err(); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if strings.TrimSpace(engineFrom) == "" {
		return DataWeaveToolchainStatus{}, fmt.Errorf("--engine-from requires a DataWeave executable or directory")
	}
	source, err := filepath.Abs(engineFrom)
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	info, err := os.Lstat(source)
	if err != nil {
		return DataWeaveToolchainStatus{}, fmt.Errorf("locate DataWeave helper: %w", err)
	}
	if info.IsDir() {
		source = filepath.Join(source, dataweave.ExecutableName())
	}
	return installDataWeave(ctx, source, "")
}

func installDataWeave(ctx context.Context, source, expectedSHA string) (DataWeaveToolchainStatus, error) {
	if err := ctx.Err(); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if err := checkDataWeaveDirectory(filepath.Dir(source), false); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	input, err := openDataWeaveFile(source)
	if err != nil {
		return DataWeaveToolchainStatus{}, fmt.Errorf("open DataWeave helper: %w", err)
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0 {
		return DataWeaveToolchainStatus{}, fmt.Errorf("DataWeave helper is not executable: %s", source)
	}

	root, err := dataWeaveRoot(true)
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	stage, err := os.MkdirTemp(root, ".install-")
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	defer os.RemoveAll(stage)

	stagedEngine := filepath.Join(stage, dataweave.ExecutableName())
	checksum, err := copyDataWeaveEngine(input, stagedEngine)
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if expectedSHA != "" && checksum != expectedSHA {
		return DataWeaveToolchainStatus{}, fmt.Errorf("DataWeave helper SHA-256 does not match this Glade release: %s", source)
	}
	if err := verifyDataWeaveVersion(ctx, stagedEngine); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if err := dataweave.VerifyExecutable(stagedEngine, checksum); err != nil {
		return DataWeaveToolchainStatus{}, fmt.Errorf("verify staged DataWeave helper: %w", err)
	}

	manifestPath := filepath.Join(root, dataWeaveManifestName)
	if err := checkDataWeaveInstallDestination(manifestPath); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	enginePath, err := dataWeavePinnedExecutable(root, checksum, true)
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if err := checkDataWeaveInstallDestination(enginePath); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	// Keep each checksum at its own path. A reader of an older manifest can
	// continue to use its helper while a different checksum is published.
	if err := dataweave.VerifyExecutable(enginePath, checksum); err != nil {
		if err := os.Rename(stagedEngine, enginePath); err != nil {
			return DataWeaveToolchainStatus{}, fmt.Errorf("publish DataWeave helper: %w", err)
		}
	}
	manifest := dataWeaveInstallation{Version: 1, EngineVersion: dataweave.EngineVersion, EngineSHA256: checksum}
	body, err := json.Marshal(manifest)
	if err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	stagedManifest := filepath.Join(stage, dataWeaveManifestName)
	if err := os.WriteFile(stagedManifest, append(body, '\n'), 0600); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if err := ctx.Err(); err != nil {
		return DataWeaveToolchainStatus{}, err
	}
	if err := os.Rename(stagedManifest, manifestPath); err != nil {
		return DataWeaveToolchainStatus{}, fmt.Errorf("publish DataWeave installation: %w", err)
	}
	return verifiedDataWeaveStatus(root, enginePath, checksum), nil
}

func copyDataWeaveEngine(input io.Reader, path string) (string, error) {
	const maxSize = 64 << 20
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return "", err
	}
	digest := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(file, digest), io.LimitReader(input, maxSize+1))
	closeErr := file.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return "", fmt.Errorf("stage DataWeave helper: %w", err)
	}
	if size == 0 || size > maxSize {
		return "", fmt.Errorf("invalid DataWeave helper size: %d bytes", size)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func verifyDataWeaveVersion(ctx context.Context, executable string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "--version")
	cmd.Dir = filepath.Dir(executable)
	cmd.Env = []string{"LANG=C.UTF-8"}
	if root := os.Getenv("SystemRoot"); root != "" {
		cmd.Env = append(cmd.Env, "SystemRoot="+root)
	}
	cmd.WaitDelay = time.Second
	var output dataWeaveCommandOutput
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run DataWeave helper --version: %w", err)
	}
	want := "glade-dataweave " + dataweave.EngineVersion
	if output.exceeded || output.String() != want+"\n" {
		return fmt.Errorf("DataWeave helper --version must print exactly %q", want)
	}
	return nil
}

// DataWeaveRuntime loads a previously installed and verified runtime.
func DataWeaveRuntime() (dataweave.Runtime, error) {
	_, rt, err := loadDataWeaveInstallation()
	return rt, err
}

// DataWeaveStatus verifies the installed helper against the local manifest.
func DataWeaveStatus() DataWeaveToolchainStatus {
	root, rt, err := loadDataWeaveInstallation()
	if err != nil {
		return DataWeaveToolchainStatus{Path: root, EngineVersion: dataweave.EngineVersion, Detail: err.Error()}
	}
	return verifiedDataWeaveStatus(root, rt.Executable, rt.SHA256)
}

func verifiedDataWeaveStatus(root, executable, checksum string) DataWeaveToolchainStatus {
	return DataWeaveToolchainStatus{
		OK: true, Path: root, Detail: "verified", EngineVersion: dataweave.EngineVersion,
		EnginePath: executable, EngineSHA256: checksum,
	}
}

func loadDataWeaveInstallation() (string, dataweave.Runtime, error) {
	root, err := dataWeaveRoot(false)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = ErrDataWeaveToolchainMissing
		}
		return root, dataweave.Runtime{}, err
	}
	manifest, err := openDataWeaveFile(filepath.Join(root, dataWeaveManifestName))
	if errors.Is(err, os.ErrNotExist) {
		return root, dataweave.Runtime{}, ErrDataWeaveToolchainMissing
	}
	if err != nil {
		return root, dataweave.Runtime{}, fmt.Errorf("open DataWeave installation manifest: %w. %s", err, dataWeaveInstallGuidance)
	}
	defer manifest.Close()

	// The manifest contains only the schema version, generation and digest.
	const limit = 4 << 10
	body, err := io.ReadAll(io.LimitReader(manifest, limit+1))
	if err != nil {
		return root, dataweave.Runtime{}, fmt.Errorf("read DataWeave installation manifest: %w", err)
	}
	if len(body) > limit {
		return root, dataweave.Runtime{}, fmt.Errorf("DataWeave installation manifest exceeds %d bytes. %s", limit, dataWeaveInstallGuidance)
	}
	var installed dataWeaveInstallation
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&installed); err != nil {
		return root, dataweave.Runtime{}, fmt.Errorf("decode DataWeave installation manifest: %w. %s", err, dataWeaveInstallGuidance)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return root, dataweave.Runtime{}, fmt.Errorf("DataWeave installation manifest has trailing data. %s", dataWeaveInstallGuidance)
	}
	if installed.Version != 1 || installed.EngineVersion != dataweave.EngineVersion || !validDataWeaveSHA256(installed.EngineSHA256) {
		return root, dataweave.Runtime{}, fmt.Errorf("invalid DataWeave installation identity. %s", dataWeaveInstallGuidance)
	}
	path, err := dataWeavePinnedExecutable(root, installed.EngineSHA256, false)
	if err == nil {
		err = dataweave.VerifyExecutable(path, installed.EngineSHA256)
	}
	if err != nil {
		return root, dataweave.Runtime{}, fmt.Errorf("verify installed DataWeave helper: %w. %s", err, dataWeaveInstallGuidance)
	}
	return root, dataweave.Runtime{Executable: path, SHA256: installed.EngineSHA256}, nil
}

func validDataWeaveSHA256(checksum string) bool {
	if len(checksum) != sha256.Size*2 || strings.ContainsAny(checksum, "ABCDEF") {
		return false
	}
	_, err := hex.DecodeString(checksum)
	return err == nil
}

func dataWeavePinnedExecutable(root, checksum string, create bool) (string, error) {
	dir := filepath.Join(root, checksum)
	if err := checkDataWeaveDirectory(dir, create); err != nil {
		return "", err
	}
	return filepath.Join(dir, dataweave.ExecutableName()), nil
}

func dataWeaveRoot(create bool) (string, error) {
	root, err := filepath.Abs(dataWeaveDirectory())
	if err != nil {
		return "", err
	}
	component := filepath.Dir(root)
	toolchains := filepath.Dir(component)
	home := filepath.Dir(toolchains)
	if create {
		if err := os.MkdirAll(home, 0700); err != nil {
			return root, err
		}
	}
	if err := checkDataWeaveDirectory(home, false); err != nil {
		return root, err
	}
	for _, dir := range []string{toolchains, component, root} {
		if err := checkDataWeaveDirectory(dir, create); err != nil {
			return root, err
		}
	}
	return root, nil
}

func checkDataWeaveDirectory(path string, create bool) error {
	if create {
		if err := os.Mkdir(path, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("DataWeave path must be a directory without symbolic links: %s", path)
	}
	return nil
}

func openDataWeaveFile(path string) (*os.File, error) {
	// An install may atomically replace the manifest between Lstat and Open.
	for range 3 {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("DataWeave path must be a regular file without symbolic links: %s", path)
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		opened, err := file.Stat()
		if err != nil {
			file.Close()
			return nil, err
		}
		if os.SameFile(info, opened) {
			return file, nil
		}
		file.Close()
	}
	return nil, fmt.Errorf("DataWeave file changed while opening: %s", path)
}

func checkDataWeaveInstallDestination(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("DataWeave install destination must be a regular file without symbolic links: %s", path)
	}
	return nil
}

// Keep the output cap on exec.Cmd's io.Copy path by using a named buffer.
type dataWeaveCommandOutput struct {
	buf      bytes.Buffer
	exceeded bool
}

func (b *dataWeaveCommandOutput) Write(data []byte) (int, error) {
	remaining := (16 << 10) - b.buf.Len()
	if len(data) > remaining {
		b.exceeded = true
		if remaining > 0 {
			b.buf.Write(data[:remaining])
		}
		return len(data), nil
	}
	return b.buf.Write(data)
}

func (b *dataWeaveCommandOutput) String() string { return b.buf.String() }
