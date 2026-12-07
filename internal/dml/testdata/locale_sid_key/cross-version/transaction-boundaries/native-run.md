Salesforce Developer scratch org, 2026-11-28

Execute Anonymous at APIs 62.0 and 68.0, in that order, in separate requests:
  System.assert(false, 'FOLD9DESCRIBE|' + User.LocaleSidKey.getDescribe().getPicklistValues().size());

Deployed project classes Fold9LocaleQueue (62.0), Fold9LocaleFinalizer (68.0),
and Fold9LocaleBoundaryTest (68.0). Submitted the Queueable with Execute
Anonymous at API 68.0. After the finalizer ran, queried the marker Account
names and recorded the counts reported by the parent and finalizer.

Ran Fold9LocaleBoundaryTest.observesFinalizer and recorded the two marker
counts from the intentional observation assertion after Test.stopTest.
