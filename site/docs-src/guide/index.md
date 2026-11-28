---
pageType: hub
canonicalTask: /guide/
title: Glade documentation
description: Install Glade, run a small local Apex test, or choose a workflow for your Salesforce DX project. Find support boundaries and recovery steps.
---

# Glade documentation

Choose the shortest path for the job in front of you.

## Run your first test

Install Glade, then run one named Apex test. Both routes run without a
Salesforce login.

<div class="docs-route-grid">
  <a class="docs-route-card" href="/guide/quickstart#sample-project">
    <strong>Try the sample</strong>
    <span>Run <code>RefinementServiceTest.createsAndLabelsFileRow</code> from the bundled example, then break it, fix it, debug it, and run it in CI.</span>
  </a>
  <a class="docs-route-card" href="/guide/quickstart#existing-project">
    <strong>Use my project</strong>
    <span>Initialize your Salesforce DX project and run one of its tests.</span>
  </a>
</div>

## Choose your interface

- [Terminal installation](/guide/installation) verifies the local binary.
- [VS Code setup](/guide/editor) installs the bundled extension and connects local tests and debugging.
- [Local Playground](/guide/playground) runs Apex in a browser served by your own machine.
- [Website capability explorer](/guide/workbench) looks up local behavior and shows illustrative replay.

## Choose a workflow

Run tests, debug Apex, work with local data, preview UI, or add a reliable local gate to CI.

[Browse workflows](/guide/workflows)

## Look up exact behavior

Use the command, configuration, error, compatibility, and local API references when you already know what you need to do.

[Open the reference](/reference/cli)

## Recover or contribute

Use [Help](/help/) for project, test, editor, data, and CI symptoms.
[Security and trust](/guide/security-trust) owns private reporting and release
verification. [Contributors](/maintainer/) covers changes to Glade itself.

::: tip Salesforce boundary
Glade runs supported paths locally. Use Salesforce for hosted services, deployment, and final production validation.
:::
