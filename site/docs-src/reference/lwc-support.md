---
description: Which LWC modules, base components, API versions and hosts work in the local preview.
pageType: reference
canonicalTask: /guide/workflows/lwc-preview
---

# LWC support

Which Lightning Web Component features work in the
[preview](/guide/workflows/lwc-preview), and where they stop.

## API versions {#api-versions}

| Question | Answer |
| --- | --- |
| Which versions are supported? | 50.0 through 68.0. Bundles at 50.0 to 57.0 are compiled with 58.0 rules. A supported version does not mean a full copy of Salesforce. |
| Which explicit bundle `apiVersion` values are accepted? | Whole versions from 49.0 through 68.0. 49.0 to 57.0 compile as 58.0. Accepted is not the same as supported. |
| What does an unversioned bundle use? | The compiler default, 68.0, whatever the project's API version. |

Module availability follows the version the bundle compiles as, so an
unversioned bundle sees the 68.0 module set. To stay inside the supported
window, set `apiVersion` in the bundle metadata between 50.0 and 68.0. Bundle,
source and HTTP endpoint versions are independent: keep the version you intend
for Salesforce, and do not raise it only to make a preview compile.

The bundled LWC toolchain pins `@lwc/compiler` 9.4.3. That compiler's default
is separate from each component's explicit metadata version.

Glade models useful local LWC development paths.
It does not promise exact Lightning Experience chrome, hosted Flow Builder behavior, or every `lightning-*` edge.
Keep Salesforce validation for hosted platform behavior.

## Hosts

<!--@include: ../../../docs/LWC_SUPPORT.md#hosts-->

## Runtime services

<!--@include: ../../../docs/LWC_SUPPORT.md#runtime-services-->

## Limits and evidence

These are local implementation labels, not current Salesforce verification.
The source's `supported-local` capture status means local browser evidence;
`supported` rows require separate local and Salesforce comparison evidence.
A prepared target or download release label does not establish either result.

## Detailed source

- [LWC preview options](/guide/lwc-local-shell)
- [Preview LWC](/guide/workflows/lwc-preview)
- [LWC support rows](https://github.com/glade-sh/glade/blob/main/docs/LWC_SUPPORT.md)
