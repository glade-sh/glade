A fresh 1-day Developer scratch org (a campaign Dev Hub) was
created for this capture and deleted and verified gone after the run.
Capture date: 2026-11-23 UTC. sf: @salesforce/cli/2.159.7; Chromium headless
(Google Chrome for Testing, playwright cache build chromium-1234).

Route: the eight exposed `lightning__UrlAddressable` probe bundles under
`bundles/` were deployed to the one org (single deploy; the per-bundle deploy
acceptance rows live in `bundle_compile_boundaries/org.tsv`), then every
probe page was opened in headless Chromium driven by Playwright. The org's
one-time front-door link rejects `/lightning/*` start URLs (it answers
`/?ec=301&startURL=%2Fhome%2Fhome.jsp`), so the capture seeds one session
page through the default front-door URL (no start URL; the org lands on
Lightning by itself) and then opens each `/lightning/cmp/c__<name>` path
with the session cookie, waiting on each probe's fact selectors (Lightning
pages never idle, so a virtual-time dump budget produces nothing). Session
URLs stayed in memory only. The raw DOM dumps were scrubbed of ids, hosts,
aliases and e-mails after the run and stay in the campaign packet, not in
this repository.

`org.tsv` records, per probe: the rendered class attribute of the styled
`p.sample`, the rendered class attribute for the string, array and object
class expressions (class-binding leg), the probe's recorded runtime
observation of `this.hostElement` / `this.style` (hostElement leg), and the
value the object-spread expression computes.

Two legs are honestly recorded as not observable through this probe and stay
covered only by the existing deploy-acceptance rows
(`bundle_compile_boundaries/org.tsv`): the scope token does not appear in
the rendered class attribute at either version of the 58/59 pair (native
renders the static class list alone, `sample`), so G-58-59-03's obfuscated
token values are a served-module artifact; and the spread probe's
served-module markers matched at BOTH versions of the 59/60 pair (the native
served module contains `objectSpread` text at 60 as well, and the
constructor's `super(...args)` spread matches a naive native-spread regex),
so the probe cannot separate Babel from native spread in the served bytes.
The class-binding and hostElement legs are the captured boundaries this
round fixes.

The obfuscated scope token and the obfuscated parts of any module URL are
per-deploy values; comparisons key on the token form (component-name-derived
legacy vs `lwc-` obfuscated), never the literal value. The bundle
`.js-meta.xml` apiVersion is the only source difference inside each pair.
