# LWC render behavior at the API floor

Captured 2026-11-24 UTC in a fresh 30-day Developer scratch org on a campaign Dev Hub. The org was deleted and verified absent after the capture. The capture driver deployed four synthetic URL-addressable bundles and a control; a headless Chromium browser opened each bundle through Lightning. The bundle metadata declares API 50.0 or 57.0. The recorded DOM class attributes and component observations are in `internal/lwc/compile/testdata/conformance/bundle_render_floor/org.tsv`.

At both versions, string class expressions render as `a b`, array expressions as `c,d`, and object expressions as `[object Object]`. Both `this.hostElement` and `this.style` are undefined. These are observations for the included probe shapes; they do not establish equivalence for arbitrary older bundles. The existing `bundle_render_boundaries` capture records the corresponding API 61 and 62 boundary.
