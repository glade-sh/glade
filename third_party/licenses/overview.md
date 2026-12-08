The Linux and macOS CLI archives contain the Go binary, its embedded browser
assets, and a shared payload. The shared payload contains the installed LWC
toolchain tree, vendored SLDS assets, and the bundled VS Code extension.
The Go table also identifies required modules outside the four release
targets. The npm bundle lists use actual Vite and esbuild output inputs. The
LWC table covers the entire pinned tree because the release copies it. The
website, frontend build tools (except shipped runtime snippets), and tests
are outside these artifact inventories.

Go archives include the Go 1.27.4 toolchain license (BSD-3-Clause), notices
for its standard-library vendored golang.org/x/crypto, golang.org/x/net,
golang.org/x/sys, and golang.org/x/text snapshots (BSD-3-Clause), and original
module notices in THIRD_PARTY_NOTICES/. The compiled stablemath fork carries
the Go BSD-3-Clause and original FreeBSD/Sun notices. The bundled CLDR 46
root collation data and CLDR 48 tailorings exported through ICU 78.1 carry
Unicode License V3. The release notice manifest includes both components. The vendored Apex parser uses MIT and incorporates the
MIT tree-sitter-sfapex grammar at commit
94f1e55064e1136738c30ea9a326e63406107a35. Its upstream text is in
LICENSE.tree-sitter-sfapex. SQLite 3.54.1 is public domain. The BSD-3-Clause
modernc.org/libc module also carries MIT and BSD notices for incorporated
code, including musl. The SQLite and libc module notice files explain these
additional terms. LWC ships original npm notices in node_modules, including
the isarray MIT notice inside its README. The VSIX includes
extension/out/THIRD_PARTY_NOTICES.txt.

## Review findings

- No copyleft code was identified in the four CLI targets or shipped JS.
  MPL-2.0 lightningcss is a playground build tool and MPL-2.0 golang-lru is
  in the Go module graph outside these release targets. The separately
  provisioned DataWeave engine has EPL-2.0 mail components and source
  distribution terms. See internal/dataweave/THIRD-PARTY-NOTICES.md for that
  separate distribution.
- go-localereader v0.0.1 has no license file or source license header in
  the pinned module. No package from that module was found in the four input
  package graphs. Resolve the license before any release target links it.
- SLDS 1 CSS declares BSD-3-Clause. The license for Salesforce's upstream Sass
  sources accompanies the bundled styles. Icons and images carry separate
  CC-BY-ND-4.0 attribution and redistribution terms. All copied icon and image
  files match the pinned npm tarball byte for byte. SLDS 2 ships under
  Salesforce's custom Terms of Use, including a requirement to reproduce the
  terms. Both Creative Commons asset texts and the SLDS 2 terms ship in the
  copied SLDS directories.
- The playground assets had no consolidated redistribution notices. The
  notices below include the available shipped package texts and the common
  Radix MIT text for Radix packages whose tarballs omit it. The
  react-remove-scroll-bar 2.3.8 tarball declares MIT and omits the license
  file. The full MIT notice below comes from the upstream repository at the
  pinned commit.
  https://github.com/theKashey/react-remove-scroll-bar/blob/8ca9ba5ea52de03308fe8ced94f7b159a44d28ff/LICENSE
- caniuse-lite is CC-BY-4.0 data. Its package identifies the data source as
  Can I Use (https://caniuse.com/) and the full license accompanies the tree.
  Credit to Can I Use is included here.

## Stablemath source notices

The compiled FreeBSD math routines include the following notices.

    Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.

    Developed at SunPro, a Sun Microsystems, Inc. business.
    Permission to use, copy, modify, and distribute this
    software is freely granted, provided that this notice
    is preserved.

    Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.

    Developed at SunSoft, a Sun Microsystems, Inc. business.
    Permission to use, copy, modify, and distribute this
    software is freely granted, provided that this notice
    is preserved.

    Copyright (C) 2004 by Sun Microsystems, Inc. All rights reserved.

    Permission to use, copy, modify, and distribute this
    software is freely granted, provided that this notice
    is preserved.

## Updating the inventory

When updating Go pins or replacements, review the upstream license and
target dependencies and update third_party/licenses/go.tsv. For VSIX changes,
run npm ci in contrib/vscode-glade, then run
npm run bundle -- --record-license-inventory there. For embedded playground
changes, run npm ci and npm run build in internal/playground/web and review
the regenerated bundle inventory and the notice texts. Update
third_party/licenses/playground.txt with any new or changed upstream texts.
Run scripts/release-licenses.py --write and review the resulting inventory.
Run scripts/release-licenses.py to check it.
