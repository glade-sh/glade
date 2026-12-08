# Action Plan Template fixture

`ActionPlanTemplateFixtureTest.requiresPublishedTemplate` checks the data a
`SeeAllData` test needs before indexing its first template. Its first query
filters only by name. An empty result fails the supplied assertion before the
route under test can run. A draft with that name satisfies the first assertion
but still lacks the published data the route needs.

The fixture owns one Account template named `Seeded Test Template`, its
published version, and a Task item linked to that version. The API value for
Published is `Final` on both the template and the version. [ActionPlanTemplate](https://developer.salesforce.com/docs/industries/life-sciences-dev-guide/guide/sforce-api-objects-actionplantemplate.html)
· [ActionPlanTemplateVersion](https://developer.salesforce.com/docs/industries/life-sciences-dev-guide/guide/lsc-sforce-api-objects-actionplantemplateversion-kam.html)

## Local control

From the repository root, run the named test. It runs the same Apex method
twice, first with no matching data, then with the three related rows from
`published.json`. The JSON models the rows read by the probe.

```sh
CGO_ENABLED=1 go test -p 2 -count=1 -run '^TestActionPlanTemplateFixture$' -v ./internal/apextest
```

## Salesforce capture

Live verification in an Action Plans org is pending.

Use a fresh, authorized Enterprise scratch org provisioned with
`config/project-scratch-def.json` from this directory. Enable Action Plans,
assign the applicable Action Plans license and permission set, and grant the
test operator Access Activities and permission to create and publish templates
for Account. The operator also needs Apex deploy and test access. [Set up Action Plans](https://help.salesforce.com/s/articleView?id=ind.fsc_action_plans_admin_setup.htm&language=en_US&type=5)

1. From this directory, deploy `force-app` to that scratch org. The probe
   class uses API 68.0. With `SCRATCH_ORG` set to the authorized target, run
   the named method before seeding.

   ```sh
   sf project deploy start --source-dir force-app --target-org "$SCRATCH_ORG" --wait 15 --json |
     jq '{status, deployment: .result.status}'
   sf apex run test --tests ActionPlanTemplateFixtureTest.requiresPublishedTemplate \
     --target-org "$SCRATCH_ORG" --synchronous --json |
     jq '[.result.tests[] | {Outcome, missingTemplate: ((.Message // "") | contains("This test requires a seeded template"))}]'
   ```

2. In Lightning, open **Action Plan Templates** and create `Seeded Test Template`.
   Select the Industries plan type and Account target. Add one task with subject
   `Seeded Test Task`, Normal priority, one day to complete, and Action Plan
   Creator as assignee. Save the task and publish the template. [Create action plan templates and tasks](https://trailhead.salesforce.com/content/learn/modules/action-plans-for-industries/create-action-plan-templates-and-tasks)

3. Repeat the same `sf apex run test` command. The expected pair is one
   failure at the missing-template assertion followed by one pass. Record the
   two outcomes and source API. A deployment error, inaccessible object, or
   empty test selection leaves the comparison open.
