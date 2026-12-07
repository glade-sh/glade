Salesforce Developer scratch org (campaign Dev Hub pool), capture date
2026-11-22 UTC, sf @salesforce/cli/2.157.8; org deleted and verified gone
after the run (RUN-FACTS.txt in the fixture).
Route: saved-class deploys (istest) at API 65.0 and 66.0, one org for all
four rows. Probes are DfProbe (the API 65 reference guide's top-level
Database.DeleteFilter enum) and SbProbe
(Salesforce_Backup.SalesforceBackupIntegrationUtil), each saved per
version; SymControl is the deploy-path control.
Observation: neither name is a referenceable Apex type at EITHER version;
each probe class fails to deploy with "Invalid type: <name>". The 65->66
guide diff that drops both names is therefore a doc reorganization, not a
66.0 removal gate.
