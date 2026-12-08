# Two Sites with a guest login collision

On 2026-12-04 UTC a fresh Enterprise scratch org used the Communities feature and
enabled networks as in the parent scratch definition. The administrator deployed
the parent landing page and a copy of the active Site named ProbeGuestSite2 with
master label Probe Guest Site2 and prefix probeguest2.

The administrator queried the Site's GuestUserId and GuestUser.Username. The
login's local part matched the Site name, ignoring case. The administrator
removed the trailing 2 from the login's local part, kept the domain, and updated
the linked User. A second query confirmed that the first Site's guest now held
the login corresponding to ProbeGuestSite. The administrator then deployed the
parent ProbeGuestSite metadata unchanged. Both Sites used the same landing page.

At each integer REST API version from 50.0 through 68.0 the administrator ran
this SOQL query with the matching Salesforce CLI API version.

```sql
SELECT Name, GuestUserId, GuestUser.Username, GuestUser.IsActive,
       GuestUser.UserType, GuestUser.Profile.UserType,
       GuestUser.Profile.UserLicense.Name
FROM Site WHERE Name IN ('ProbeGuestSite', 'ProbeGuestSite2')
```

The counts are the number of Site rows, distinct non-null GuestUserIds, and
distinct active guests whose user and profile types are Guest and whose license
is Guest User License. The final column compares ProbeGuestSite2's GuestUserId
with its value before ProbeGuestSite was added. The query also confirmed that
the first guest kept its updated login.

The Dev Hub confirmed deletion of the scratch org after capture.
