# URL-addressable LWC navigation (G-60-61-02): rendered-page capture

Question: what does a native scratch org serve at the URL-addressable
component route `/lightning/cmp/c__<Component>`, which page reference does a
`lightning__UrlAddressable` component's `CurrentPageReference` wire deliver,
which URL does `NavigationMixin.GenerateUrl` produce for a
`standard__component` page reference, and does any of it differ across the
bundle API 60.0 -> 61.0 boundary the release note names?

## Setup

- Fresh 1-day Developer scratch org (campaign Dev Hub, no features), deleted
  and verified gone after the run.
- Two identical exposed `lightning__UrlAddressable` probe components,
  `navProbe60` (bundle apiVersion 60.0) and `navProbe61` (61.0). Each renders
  the serialized `CurrentPageReference`, the `GenerateUrl` output for both
  componentName input shapes (`c__navProbeNN` and `c:navProbeNN`), and the
  page's own path.
- Each probe page opened through the org's front-door login in headless
  Chromium driven by Playwright, waiting on the probe's fact selectors; the
  session URLs stayed in memory.
- Boundary rows open the same components with a non-`c__` state key
  (`plainname=1`) to record what native does with state the route does not
  own.

`org.tsv` records, per probe page: whether the native route served the
component, the `CurrentPageReference` JSON, the `GenerateUrl` results for both
componentName input shapes, and the page path after load.
