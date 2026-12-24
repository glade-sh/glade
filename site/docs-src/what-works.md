---
title: What works in Glade
titleTemplate: false
pageType: compatibility
canonicalTask: /what-works
description: See which Salesforce features run on your computer, which have limits and which need an org.
aside: false
---

<script setup>
import GladeSupportExplorer from '../.vitepress/theme/GladeSupportExplorer.vue'
</script>

# What works

Glade runs Apex, LWC and Visualforce on your computer. It is not a full copy of Salesforce. Run your final tests in an org before you release.

## Runs in Glade {#runs}

Classes, triggers, SOQL, DML, Apex tests and anonymous Apex. Mock your callouts.

## Runs with limits {#limits}

LWC and Visualforce previews, permissions and sharing, Flow, assignment and duplicate rules, managed packages, search, email and HTTP mocks, DataWeave, Slack previews.

- DataWeave needs an optional helper. Install it with `glade toolchain install dataweave`.
- Slack apps run in a [local preview](/guide/local-api-server#preview-an-apex-slack-app) and Apex tests. A connected Slack workspace still needs Salesforce and Slack.

Read [Known limits](/guide/known-limitations) and the [limits by area](/reference/apex-support#limits-by-area).

## Needs an org {#needs-an-org}

Live logins, deploy and retrieve, approval routing, Experience Cloud setup, email and event delivery, exact CPU limits.

## Versions {#versions}

Glade supports Salesforce API 50 to 68 for Apex, LWC and Visualforce, with these limits:

- LWC bundles at 50 to 57 are compiled with version 58 rules. Version 49 is accepted, but not supported.
- Apex below 50 runs as 50, with a notice.
- A supported version does not mean a full copy of Salesforce.

The [version table](/guide/known-limitations#api-versions-are-separate-contracts) has the rest.

<GladeSupportExplorer />

No match? That does not mean it fails. Try your test, then check [Known limits](/guide/known-limitations).
