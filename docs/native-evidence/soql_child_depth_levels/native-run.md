Salesforce Developer scratch org (campaign Dev Hub pool), capture date
2026-11-22 UTC, sf @salesforce/cli/2.157.8; org deleted and verified gone
after the run (RUN-FACTS.txt in the fixture).
Route: anonymous Apex at API versions 60.0, 61.0 and 62.0, one org for all
twelve rows. Probes are depth2.apex through depth5.apex: the docs' own
parent-to-child chain Account > Contacts > Assets > WorkOrders >
WorkOrderLineItems, one level at a time, reporting DEPTH_OK levels=<n>
rows=1 on success (the org held one Account).
Observation: depth two runs at every version; depth three and deeper
reject at API 60.0 with "SOQL statements cannot query aggregate
relationships more than 1 level away from the root entity object." and
run at 61.0 and 62.0, including the five-level chain. Two earlier attempts
of the packet that deployed custom-object chains hit scratch-org custom
field materialization problems and are recorded in the packet directory;
this capture uses standard relationships only.
