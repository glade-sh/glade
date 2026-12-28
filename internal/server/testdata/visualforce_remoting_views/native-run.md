# List views in a Visualforce remote action

On 2026-12-27 UTC two fresh Developer scratch orgs ran the same browser
observations at APIs 50.0, 62.0, 67.0 and 68.0. Both were deleted and
verified gone. Each line of [org.tsv](org.tsv) records five successful
callbacks, in order, from the page at that API.

Deploy the [controller and Account view](../../visualforce_remoting_views_test.go)
with a Visualforce page using that controller. Give both the class and page
the API version of the row. The capture used a distinct class and page
per API. Open the page, then call the controller's remote action once
per column using the column heading as its argument.

```js
Visualforce.remoting.Manager.invokeAction(
  '{!$RemoteAction.AjaxController.observe}', kind, callback,
  {buffer: false, escape: true}
)
```

The ready call checks dispatch. The page call checks whether
`ApexPages.currentPage()` is null. The query checks the deployed view's
developer name. The locator and list calls check the label returned by
`getListViewOptions()` using the two constructor forms.

The separate executeAnonymous controls used the same constructor forms.
Both runs completed all four query-locator controls. The list constructor
returned the no-context fault in seven calls. The remaining API 68.0
control in the second run returned an unexpected error without that detail.
The capture driver classified the faults as internal errors and exited 3.
No anonymous result is inferred from the remoting observations. The
[existing anonymous and test rows](../../../apextest/testdata/conformance/standard-set-filter-id/org.tsv)
remain the controls for those routes.
