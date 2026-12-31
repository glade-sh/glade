import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";

const getStarted = await readFile(new URL("../docs-src/get-started.md", import.meta.url), "utf8");
const lwcSupport = await readFile(new URL("../docs-src/reference/lwc-support.md", import.meta.url), "utf8");
const limits = await readFile(new URL("../docs-src/guide/known-limitations.md", import.meta.url), "utf8");
const examplesGuide = await readFile(new URL("../docs-src/guide/playground.md", import.meta.url), "utf8");
const siteInstallation = await readFile(new URL("../docs-src/guide/installation.md", import.meta.url), "utf8");
const localTesting = await readFile(new URL("../docs-src/guide/workflows/apex-tests.md", import.meta.url), "utf8");
const lwcShell = await readFile(new URL("../docs-src/guide/lwc-local-shell.md", import.meta.url), "utf8");
const localAPIRoutes = await readFile(new URL("../docs-src/guide/local-api-server.md", import.meta.url), "utf8");
const cliReference = await readFile(new URL("../docs-src/reference/cli.md", import.meta.url), "utf8");
const jsonSchema = await readFile(new URL("../docs-src/reference/output.md", import.meta.url), "utf8");
const siteSecurityTrust = await readFile(new URL("../docs-src/guide/security-trust.md", import.meta.url), "utf8");
const repoInstallation = await readFile(new URL("../../docs/INSTALL.md", import.meta.url), "utf8");
const repoSecurityTrust = await readFile(new URL("../../docs/SECURITY_TRUST.md", import.meta.url), "utf8");
const securityPolicy = await readFile(new URL("../../SECURITY.md", import.meta.url), "utf8");
const releaseVerifier = await readFile(new URL("../../scripts/verify-release-download.sh", import.meta.url), "utf8");
const releaseNotes = await readFile(new URL("../../docs/RELEASE_NOTES.md", import.meta.url), "utf8");
const cliOutputContract = await readFile(new URL("../../docs/CLI_OUTPUT_CONTRACT.md", import.meta.url), "utf8");

test("first-run docs initialize a project before doctor", () => {
	const commandBlocks = [...repoInstallation.matchAll(/```bash\n([\s\S]*?)```/g)].map((match) => match[1]);
	const initBlocks = commandBlocks.map((block, index) => ({ block, index })).filter(({ block }) => block.includes("glade init --project"));
	assert.ok(initBlocks.length > 0, "the install guide should initialize the project");
	for (const [index, block] of commandBlocks.entries()) {
		if (!block.includes("glade doctor")) continue;
		assert.ok(initBlocks.some((init) => init.index < index || (init.index === index && block.indexOf("glade init --project") < block.indexOf("glade doctor"))), "doctor should run only after initialization");
	}
	assert.doesNotMatch(siteInstallation, /```bash\nglade doctor\n/);
});

test("get started runs a test class in three steps and offers the downloadable sample", () => {
	assert.deepEqual([...getStarted.matchAll(/^## (\d)\. /gm)].map((match) => match[1]), ["1", "2", "3"]);
	assert.match(getStarted, /curl -fsSL https:\/\/glade\.sh\/install\.sh \| sh\nexport PATH="\$HOME\/\.local\/bin:\$PATH"/);
	assert.match(getStarted, /glade test --class MyTest/);
	assert.match(getStarted, /curl -fsSLO https:\/\/glade\.sh\/case-status\.zip\nunzip case-status\.zip\ncd case-status\nglade test/);
	assert.match(getStarted, /no Salesforce project found/);
	assert.match(getStarted, /irm https:\/\/glade\.sh\/install\.ps1 \| iex/);
	assert.doesNotMatch(getStarted, /There is no Windows version/);
	assert.doesNotMatch(getStarted, /glade (?:init|doctor)/);
	assert.match(siteInstallation, /\[Get started\]\(\/get-started\)/);
});

test("installation choices link to canonical task guides", () => {
  for (const route of ["security-trust#release-proof", "editor", "workflows/ci"]) {
    assert.match(siteInstallation, new RegExp(`href="/guide/${route}"`));
  }
});

test("installation docs disclose both destinations, shell setup, and strict verification", () => {
  for (const installationDoc of [siteInstallation, repoInstallation]) {
    assert.match(installationDoc, /GLADE_INSTALL_DIR/);
    assert.match(installationDoc, /GLADE_HOME/);
    assert.match(installationDoc, /binary, including parser support/);
    assert.match(installationDoc, /LWC runtime\/toolchain and bundled editor assets/);
    assert.doesNotMatch(installationDoc, /about 229 MB on disk/i);
    assert.match(installationDoc, /\.zshrc/);
    assert.match(installationDoc, /\.bashrc/);
    assert.match(installationDoc, /GLADE_REQUIRE_PROVENANCE=1/);
  }
});

for (const [route, doc] of [["known-limitations", limits]]) {
	test(`${route} keeps v0.3.0 API axes and Salesforce proof separate`, () => {
		assert.match(doc, /Apex source \| 50\.0-68\.0/);
		assert.match(doc, /Visualforce \| 50\.0-68\.0/);
		assert.match(doc, /Apex source below 50\.0 \| Unsupported\. It runs as 50\.0, with a notice/);
		assert.match(doc, /LWC bundles \| 50\.0-68\.0\. Bundles at 50\.0-57\.0 compile with 58\.0 rules; 49\.0 is accepted, not supported/);
		assert.match(doc, /Do not (?:bump|raise|upgrade|change)[\s\S]*?metadata/i);
		assert.match(doc, /65\.0, 66\.0, 67\.0, (?:and )?68\.0/);
		assert.match(doc, /60\.0, 65\.0, 66\.0, 67\.0, (?:and )?68\.0[^\n]*default 65\.0/);
		assert.match(doc, /Salesforce (?:validation|deployment)|Salesforce was not contacted|did not log in to Salesforce/);
	});
}

test("lwc-local-shell keeps bundle versions separate from source, HTTP, and Salesforce proof", () => {
	assert.match(lwcShell, /reference\/lwc-support#api-versions/);
	assert.match(lwcSupport, /Whole versions from 49\.0 through 68\.0\. 49\.0 to 57\.0 compile as 58\.0\./);
	assert.match(lwcSupport, /The compiler default, 68\.0/);
	assert.match(lwcSupport, /Bundle,\s+source and HTTP endpoint versions are independent/);
	assert.match(lwcShell, /does not contact Salesforce/);
});

test("local-api-routes keeps endpoint versions separate from source, bundles, and Salesforce proof", () => {
	assert.match(localAPIRoutes, /checked endpoint set is 60\.0, 65\.0, 66\.0, 67\.0, and 68\.0 \(default 65\.0\)/);
	assert.match(localAPIRoutes, /Endpoint versions are separate from Apex source and LWC API versions/);
	assert.match(localAPIRoutes, /not evidence that Salesforce was contacted/);
});

test("CLI, JSON schema, and release notes describe first-run contracts", () => {
	assert.match(cliReference, /`schemaVersion`[\s\S]{0,125}`1\.1`/);
	assert.match(cliReference, /`--once` to write a managed example project without starting a server/);
	assert.match(jsonSchema, /v0\.3\.0[\s\S]{0,100}flattened `1\.1`/);
	assert.match(jsonSchema, /50\.0 through 68\.0 checked window/);
	assert.match(jsonSchema, /does not mean Salesforce was queried/);
	assert.match(cliOutputContract, /currently `1\.1`/);
	const v030Notes = releaseNotes.split(/^## v0\.3\.0 - \d{4}-\d{2}-\d{2}$/m)[1]?.split(/\n## /)[0];
	assert.ok(v030Notes, "release notes must include v0.3.0");
	assert.match(v030Notes, /--example refinement-service --once/);
	assert.match(v030Notes, /schema advances to `1\.1`/);
	for (const reference of [getStarted, examplesGuide, cliReference, jsonSchema]) {
		assert.doesNotMatch(reference, /v0\.2\.15 stable|Unreleased (?:source|doctor)|next Glade release adds/);
	}
	assert.match(localTesting, /\[sample\]\(\/get-started#no-project-handy\)[\s\S]*CaseServiceTest\.savesCaseStatus/);
	assert.match(cliReference, /bundled\s+\[Refinement Service example\]/);
	for (const reference of [getStarted, localTesting, cliReference]) {
		assert.doesNotMatch(reference, /SampleTest\.adds|opensFile/);
	}
});

test("manual verification uses one fail-closed, verification-only helper", () => {
  assert.match(siteSecurityTrust, /^<!-- release-verifier:start -->\n```sh\n#!\/bin\/sh$/m);
  assert.match(securityPolicy, /release-verifier:start/);
  assert.match(releaseVerifier, /manifest must contain a stable vMAJOR\.MINOR\.PATCH version/);
  assert.match(releaseVerifier, /Not extracted, installed, or executed/);
  for (const pointerDoc of [repoInstallation, repoSecurityTrust]) {
    assert.match(pointerDoc, /sh scripts\/verify-release-download\.sh/);
  }
  assert.match(releaseVerifier, /^set -eu$/m);
  assert.doesNotMatch(releaseVerifier, /\btar\s+-|\.\/glade\s+version/);
  assert.match(siteInstallation, /\[Security\]\(\/guide\/security-trust\)[^\n]*canonical/);
});

test("public trust documentation explains plugin execution boundaries", () => {
  assert.match(siteSecurityTrust, /Plugins are executables/);
  assert.match(siteSecurityTrust, /current OS user/);
  assert.match(siteSecurityTrust, /minimal environment/);
  assert.match(siteSecurityTrust, /not separately signed/);
});

test("v0.3.0 release notes retain daemon upgrade guidance", async () => {
  const releaseNotes = await readFile(new URL("../../docs/RELEASE_NOTES.md", import.meta.url), "utf8");
  const current = releaseNotes.split(/^## v0\.3\.0 - \d{4}-\d{2}-\d{2}$/m)[1]?.split(/\n## /)[0];
  assert.ok(current, "release notes must include v0.3.0");
  assert.match(current, /Stop old test servers with the original binary before upgrading/);
  assert.match(current, /glade test daemon stop/);
  assert.match(current, /preserves its socket and PID file/);
});
