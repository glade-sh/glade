# Salesforce CLI SOAP Debugonly preset

Run `sf apex run --api-version <version> --file debug.apex --json` against a
Developer scratch org. The CLI sends the `DEBUGONLY` preset to SOAP Execute
Anonymous by default. This probe is specific to the anonymous SOAP route.

Each request from API 50.0 through 68.0 compiled and succeeded. Every log
included the submitted source, used the two captured categories, included
the DEBUG message, suppressed the FINE message, and reported a 10,000,000-byte
heap cap. The table retains the categories, severity observations, and cap.

[Salesforce SDK default](https://github.com/forcedotcom/salesforcedx-apex/commit/f836bd61f1456884a1e66b51fddf473e8bc6807d)

For the `timezone/org.tsv` capture, update the scratch user's `TimeZoneSidKey`
and run `System.debug(UserInfo.getTimeZone().getID());` through the same CLI
route. The December 2026 capture retains the two final `USER_INFO` fields
at APIs 50.0, 62.0, 67.0 and 68.0.
