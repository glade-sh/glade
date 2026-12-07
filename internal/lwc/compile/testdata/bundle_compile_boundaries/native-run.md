A fresh 1-day Developer scratch org (a campaign Dev Hub) was created for
this capture and deleted and verified gone after the run.
Capture date: 2026-11-23 UTC. sf: @salesforce/cli/2.159.7.
Route: the campaign per-bundle deploy driver (one LightningComponentBundle
deployed alone per row against the one org, control Apex class deployed and
run first; raw per-variant sf JSON scrubbed of ids, hosts, aliases and
e-mails). org.tsv records each variant's deploy status and first error.
Each bundle carries its own .js-meta.xml apiVersion; the project's
sourceApiVersion was 62.0. The pairs cover the LWC bundle-compile boundary
gates: css58/css59 (G-58-59-03 scope tokens), ih58/ih59 (G-58-59-02 invalid
HTML), sp59/sp60 (G-59-60-05 native spread), gcb61/gcb62 (G-61-62-04 class
object binding) and hs61/hs62 (G-61-62-05 this.hostElement/this.style).
Observation: every valid pair deploys at BOTH versions of its boundary, and
the invalid-HTML pair rejects at BOTH with LWC1078 — none of the five
behaviors is a bundle-compile acceptance boundary. The release-note
behaviors (scope-token values, rendered class attribute, hostElement
availability, transpilation output) are render/runtime artifacts that a
deploy cannot observe; recording that limit is why per-bundle results were
added to the capture tooling this round.
