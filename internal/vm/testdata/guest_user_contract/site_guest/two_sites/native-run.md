# Two deployed Visualforce Sites

On 2026-12-03 UTC a fresh Developer scratch org used the parent fixture's
scratch definition, page, and active Site. A second copy of the Site, named
SecondGuestSite, used master label Second Guest Site and prefix secondguest.
Both Sites used the same landing page.

After deployment the administrator ran this SOQL query at APIs 62.0 and 67.0.

```sql
SELECT GuestUserId, GuestUser.IsActive, GuestUser.UserType,
       GuestUser.Profile.UserType, GuestUser.Profile.UserLicense.Name
FROM Site WHERE Name IN ('ProbeGuestSite', 'SecondGuestSite')
```

The last column counts active users with user and profile type Guest and
license name Guest User License. The Dev Hub confirmed scratch org deletion.

## API 50.0 through 68.0 repeat

On 2026-12-07 UTC, Salesforce CLI 2.159.7 issued two independent REST SOQL
queries at each API version before the second Site deployment and two after
it. The same fresh Enterprise scratch org was used for the collision probe
and this control. It used the parent scratch definition with the edition
overridden to match the original collision probe.

After the collision probe, the administrator captured the existing
ProbeGuestSite link, deployed SecondGuestSite, and ran the query above
against those two named Sites only. The result records whether
ProbeGuestSite kept its original guest link. Metadata was deployed at
API 68.0 and each query used the version recorded in its row.
The Dev Hub verified deletion of the scratch org.
