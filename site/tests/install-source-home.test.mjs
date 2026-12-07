import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { link, mkdir, mkdtemp, readFile, rm, stat, symlink, writeFile } from "node:fs/promises";
import { arch, platform, tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { test } from "node:test";

const repo = fileURLToPath(new URL("../../", import.meta.url));

for (const script of ["site/install.sh", "internal/gladecli/update_installer.sh"]) {
  test(`${script} rejects a symlinked install marker before acquiring the binary lock`, async (t) => {
    const root = await mkdtemp(join(tmpdir(), "glade-lock-"));
    t.after(() => rm(root, { recursive: true, force: true }));
    const share = join(root, "share");
    const bin = join(root, "bin");
    await mkdir(share);
    // A pending marker also stops older installers before recovery or download.
    const target = join(root, "pending-marker");
    await writeFile(target, "P");
    await symlink(target, join(share, ".install.lock"));
    const result = spawnSync("sh", [join(repo, script)], {
      env: { HOME: root, PATH: process.env.PATH, GLADE_HOME: share, GLADE_INSTALL_DIR: bin },
      encoding: "utf8",
      timeout: 10000,
    });
    assert.ifError(result.error);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /could not acquire toolchain install lock/);
    assert.equal(await readFile(target, "utf8"), "P");
    await assert.rejects(stat(join(bin, ".glade-install.lock")), { code: "ENOENT" });
  });

  for (const existing of [false, true]) {
    test(`${script} rejects a data home linked into a checkout (glade ${existing ? "present" : "absent"})`, async (t) => {
      const root = await mkdtemp(join(tmpdir(), "glade-linked-parent-"));
      t.after(() => rm(root, { recursive: true, force: true }));
      const checkout = join(root, "checkout");
      await mkdir(checkout);
      await writeFile(join(checkout, "go.mod"), "module synthetic\n");
      if (existing) await mkdir(join(checkout, "glade", "third_party", "lwc"), { recursive: true });
      const xdg = join(root, "xdg");
      await symlink(checkout, xdg);
      const result = spawnSync("sh", [join(repo, script)], {
        env: { HOME: root, PATH: process.env.PATH, XDG_DATA_HOME: xdg, GLADE_INSTALL_DIR: join(root, "bin"), GLADE_DOWNLOAD_BASE: "file:///nonexistent", GLADE_VERSION: "v9.9.9" },
        encoding: "utf8",
        timeout: 10000,
      });
      assert.ifError(result.error);
      assert.notEqual(result.status, 0);
      assert.match(result.stderr, /source checkout/);
      if (existing) {
        await assert.rejects(stat(join(checkout, "glade", ".install.lock")), { code: "ENOENT" });
      } else {
        await assert.rejects(stat(join(checkout, "glade")), { code: "ENOENT" });
      }
    });
  }

  test(`${script} preserves a checkout file hard-linked to the install lock`, async (t) => {
    const root = await mkdtemp(join(tmpdir(), "glade-lock-"));
    t.after(() => rm(root, { recursive: true, force: true }));
    const checkout = join(root, "checkout");
    const share = join(root, "share");
    const bin = join(root, "bin");
    await mkdir(checkout);
    await mkdir(share);
    await mkdir(bin);
    const mod = join(checkout, "go.mod");
    const contents = "module example\n";
    await writeFile(mod, contents);
    await link(mod, join(share, ".install.lock"));
    await writeFile(join(bin, "curl"), "#!/bin/sh\nexit 1\n", { mode: 0o755 });
    const result = spawnSync("sh", [join(repo, script)], {
      env: { HOME: root, PATH: `${bin}:${process.env.PATH}`, GLADE_HOME: share, GLADE_INSTALL_DIR: bin },
      encoding: "utf8",
      timeout: 10000,
    });
    assert.ifError(result.error);
    assert.equal(await readFile(mod, "utf8"), contents);
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /install lock must have a single link/);
  });
}

test("installer refuses to overwrite an explicitly selected source checkout", async () => {
  const root = await mkdtemp(join(tmpdir(), "glade-xdg-"));
  const host = join(root, "host"), payload = join(root, "payload"), xdg = join(root, "xdg"), home = join(root, "home");
  const version = "v9.9.9", os = platform() === "darwin" ? "darwin" : "linux", cpu = arch() === "arm64" ? "arm64" : "amd64";
  const archive = `glade_${version}_${os}_${cpu}.tar.gz`;
  await mkdir(join(host, version), { recursive: true });
  await mkdir(join(payload, "share/glade/third_party/lwc"), { recursive: true });
  await writeFile(join(payload, "glade"), "#!/bin/sh\nexit 0\n", { mode: 0o755 });
  await writeFile(join(payload, "share/glade/third_party/lwc/compile.mjs"), "new\n");
  const packed = spawnSync("tar", ["-czf", join(host, version, archive), "-C", payload, "."], { encoding: "utf8" });
  assert.equal(packed.status, 0, packed.stderr);
  const sha = createHash("sha256").update(await readFile(join(host, version, archive))).digest("hex");
  await writeFile(join(host, version, "SHA256SUMS.txt"), `${sha}  ./${archive}\n`);
  await writeFile(join(host, version, "release-manifest.json"), JSON.stringify({version}));
  const commands = join(root, "commands");
  await mkdir(commands);
  await writeFile(join(commands, "gh"), `#!/bin/sh
case "$*" in
  "auth status --hostname github.com") exit 0 ;;
  *"attestation verify "*" -R glade-sh/glade "*"--signer-workflow glade-sh/glade/.github/workflows/release.yml"*"--source-ref refs/tags/v9.9.9"*) printf '%s\n' "$*" >> "$ATTESTATION_LOG" ;;
  *) exit 1 ;;
esac
`, { mode: 0o755 });
  const env = { ...process.env, PATH: `${commands}:${process.env.PATH}`, ATTESTATION_LOG: join(root, "attestations"), HOME: home, XDG_DATA_HOME: xdg, GLADE_VERSION: version, GLADE_DOWNLOAD_BASE: pathToFileURL(host).href, GLADE_INSTALL_DIR: join(root, "bin") };
  const checkout = join(root, "checkout");
  await mkdir(join(checkout, "third_party/lwc"), { recursive: true });
  await writeFile(join(checkout, "go.mod"), "module example\n");
  await writeFile(join(checkout, "third_party/lwc/old.mjs"), "source\n");
  env.GLADE_HOME = checkout;
  const result = spawnSync("sh", [join(repo, "site/install.sh")], { env, encoding: "utf8" });
  assert.notEqual(result.status, 0, result.stdout);
  assert.equal(await readFile(join(checkout, "third_party/lwc/old.mjs"), "utf8"), "source\n");
});

for (const selector of ["xdg", "default"]) {
  test(`installer protects source checkout selected by ${selector}`, async () => {
    const root = await mkdtemp(join(tmpdir(), "glade-checkout-"));
    const home = join(root, "home"), xdg = join(root, "xdg");
    const checkout = selector === "xdg" ? join(xdg, "glade") : join(home, ".local/share/glade");
    await mkdir(join(checkout, "third_party/lwc"), { recursive: true });
    await writeFile(join(checkout, "go.mod"), "module synthetic\n");
    await writeFile(join(checkout, "third_party/lwc/source.mjs"), "source\n");
    const env = { ...process.env, HOME: home, GLADE_INSTALL_DIR: join(root, "bin"), GLADE_DOWNLOAD_BASE: "file:///nonexistent", GLADE_VERSION: "v9.9.9" };
    delete env.GLADE_HOME; delete env.GLADE_ROOT;
    if (selector === "xdg") env.XDG_DATA_HOME = xdg; else delete env.XDG_DATA_HOME;
    const result = spawnSync("sh", [join(repo, "site/install.sh")], { env, encoding: "utf8" });
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /source checkout/);
    assert.equal(await readFile(join(checkout, "third_party/lwc/source.mjs"), "utf8"), "source\n");
  });
}
