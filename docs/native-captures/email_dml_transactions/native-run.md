The 2026-11-26 capture used a Developer scratch org. Salesforce CLI confirmed scratch-org deletion after the probes.

Probe sources and observations are in `internal/apextest/testdata/conformance/email_dml_transactions/`. The API column in `org.tsv` selects the Tooling executeAnonymous endpoint. Each script ends with `System.assert(false, 'OBS|' + JSON.serialize(obs));` for transport and rollback. The stored value is the JSON after the marker. Each observation ran in its own transaction.

The direct and named routes use observe.apex. The direct route runs that body in anonymous Apex. The named route calls EmailTxProbeN.probe in a saved class at API N. Generate the API 50–67 classes from EmailTxProbe.cls.in using the version number, observe.apex as the method body, and an empty cross-method placeholder through API 61. At APIs 62–67 the cross method calls EmailTxProbe68.save. Deploy these classes together with the project folder. Every other route runs its correspondingly named .apex file.

The control route compares opaque native IDs across an explicit savepoint rollback. Local deterministic ID allocation and forced storage collisions are separately exercised by the DML tests. The typed directory records four separate API 68 class deployments. For each successful deployment the caller read the return value of the class's run method.
