A fresh 1-day Developer scratch org (a campaign Dev Hub) was created for
this capture and deleted and verified gone after the run.
Capture date: 2026-11-23 UTC. sf: @salesforce/cli/2.159.7.
Route: the campaign per-bundle deploy driver (one LightningComponentBundle
deployed alone per row against the one org, control Apex class deployed and
run first; raw per-variant sf JSON scrubbed of ids, hosts, aliases and
e-mails). org.tsv records each variant's deploy status and first error.
Each bundle carries its own .js-meta.xml apiVersion; the project's
sourceApiVersion was 62.0. The eight variants cover the three floor-50
LWC gate ids that remained uncaptured after round 9d: qa51/qa52
(G-51-52-02 quick actions with LWC, GA at 52.0), flow55/flow56
(G-55-56-03 launch screen flows with LWC at 56.0) and cond56/cond57 plus
the legacy56/legacy57 if:true controls (G-56-57-03 improved conditional
directives at 57.0).

## Answer (pairs 51->52, 55->56 and 56->57, floor-50 extension)

- qa51 / qa52 (G-51-52-02): identical sides — a bundle whose js-meta.xml
  declares the lightning__RecordAction target with a
  `<actionType>ScreenAction</actionType>` targetConfig deploys at BOTH
  51.0 and 52.0. The Summer '21 GA is release availability on a current
  org, with no saved-bundle version cutoff for the action target; no
  version key. The row pins both sides.
- flow55 / flow56 (G-55-56-03): identical sides — a template embedding
  `<lightning-flow flow-api-name="...">` deploys at BOTH 55.0 and 56.0.
  Deploy never validates the tag against a component registry, and the
  Winter '23 note is release availability; the rendered-flow leg is the
  engine's own surface (Glade's engine gates no lightning-flow
  availability on apiVersion either). No version key; the row pins both
  sides.
- cond56 / cond57 and legacy56 / legacy57 (G-56-57-03): identical sides —
  the lwc:if / lwc:elseif / lwc:else chain deploys at BOTH 56.0 and
  57.0, and the legacy if:true directive deploys at both as well. On a
  current org the compiler admits the improved directives below their
  Spring '23 introduction version; the documented 57.0 availability is
  release availability, not a saved-bundle cutoff. No version key; the
  rows pin both sides and the legacy control's continued validity.

All three gates therefore carry the same final state as the captured
release-availability precedents (USER_MODE GA, queryWithBinds): covered
with identical sides. Glade's compile-config floor (58.0,
minimumLWCSourceAPIVersion, whose edges the native 58.0-from-62.0
deploys and the 69.0 rejection pin) keeps every captured pre-floor
version out of the vendored compiler; the window sweep rows added with
this fixture assert the accepted side of each probe at every admitted
version 58..68 and the floor rejection at 50..57.
