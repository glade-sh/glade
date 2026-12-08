package toolchaininstall

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func sourceFixture(t *testing.T, src string) []string {
	t.Helper()
	files := []string{
		"go.mod",
		"third_party/lwc/compile.mjs",
		"third_party/lwc/package-lock.json",
		"third_party/lwc/node_modules/@lwc/compiler/index.js",
		"third_party/lwc/node_modules/@lwc/engine-dom/dist/index.js",
		"lwcruntime/src/experience/cmsDeliveryApi.mjs",
		"lwcruntime/src/lightning/button.mjs",
		"lwcruntime/src/shell/app.mjs",
		"lwcruntime/src/shims/wire-adapter.mjs",
		"lwcruntime/src/shims/lds-cache.mjs",
		"lwcruntime/src/slds/slds-loader.mjs",
		"contrib/vscode-glade/dist/vscode-glade-0.0.1.vsix",
	}
	for _, rel := range files {
		writeFile(t, filepath.Join(src, filepath.FromSlash(rel)), rel, 0o644)
	}
	WriteLWCPinFixture(t, src)
	return files
}

func mockCompiler(t *testing.T) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	bin := t.TempDir()
	mock := filepath.Join(bin, "mock-compiler.mjs")
	writeFile(t, filepath.Join(bin, "node"), `#!/bin/sh
case "$1" in
  */third_party/lwc/compile.mjs)
    shift
    exec "$GLADE_TEST_REAL_NODE" "$GLADE_TEST_MOCK_COMPILER" "$@"
    ;;
esac
exec "$GLADE_TEST_REAL_NODE" "$@"
`, 0o755)
	writeFile(t, mock, `import fs from 'node:fs';
import path from 'node:path';
import readline from 'node:readline';
const lines = readline.createInterface({input: process.stdin})[Symbol.asyncIterator]();
const cfg = JSON.parse((await lines.next()).value);
const share = path.join(process.env.XDG_DATA_HOME, 'glade');
fs.readFileSync(path.join(share, 'editor/vscode-glade.vsix'));
process.stdout.write('[]\n');
await lines.next();
const emit = out => {
  const file = path.join(out, 'c/ready/ready.js');
  fs.mkdirSync(path.dirname(file), {recursive: true});
  fs.writeFileSync(file, "export default 'ready';");
  return {'c/ready': {moduleKey:'c/ready', tag:'c-ready', file}};
};
const bundles = Object.fromEntries(Object.entries(cfg.bundleOutDirs || {}).map(([key,out]) => [key,{modules:emit(out)}]));
process.stdout.write(JSON.stringify({modules:emit(cfg.outDir), bundles}));
`, 0o644)
	t.Setenv("GLADE_TEST_REAL_NODE", node)
	t.Setenv("GLADE_TEST_MOCK_COMPILER", mock)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// realTempDir returns t.TempDir() with symlinks resolved. On macOS TMPDIR is
// under /var, a symlink to /private/var; os.Getwd in a child process reports the
// resolved form while XDG_DATA_HOME would carry the lexical one, so relative
// aliases computed between the two climb through the wrong ancestors.
func realTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
