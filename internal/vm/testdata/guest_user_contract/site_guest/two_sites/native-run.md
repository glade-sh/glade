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
