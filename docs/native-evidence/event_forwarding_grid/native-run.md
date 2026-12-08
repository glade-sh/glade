# Event forwarding across Apex API versions

Native Salesforce saved Apex captures ran at APIs 50.0–68.0 in the default
Developer org shape. Both probes produced the same observation at each API
after decoding the debug pipe and parsing the JSON object.
[Captured outcomes](../../../internal/apextest/testdata/conformance/event_forwarding_grid/org.tsv)

The captures are in `ledger/native-s12-13-14-15of20.jsonl` at commit
`d16571936ed215359d766fb453f0dd27c9032787`.

| Probe | Source SHA-256 | Org shape SHA-256 |
| --- | --- | --- |
| Assertion (`fixture-aebe9e2f0c68373cf3aa`) | `8eb407482848c7d674aa90ba473b72e96b11f9c5f84b4a38e1be03d77631dfdf` | `49a1280b46a57a3bc13d7f1025763027f39f7aa957294dd5bdee5cd2cd982f2d` |
| Debug (`fixture-2d1f2b24753e96ccdfd5`) | `2e15a6bd8950859ef478a31551a635a7543f7a767ed8a1393f06f5e9b46a4469` | `8aa54761fe92ea17a7ee300237d6b752e164c2b5a466800946bf3cfc50e2f84c` |

- Assertion ledger lines 259, 335, 489, 606, 658, 749, 950, 1005, 1195, 1307,
  1382, 1555, 1596, 1741, 1933, 1993, 2196, 2312, 2505.
- Debug ledger lines 24123, 24237, 24311, 24481, 24519, 24608, 24635, 24703,
  24735, 24807, 24834, 24865, 24922, 24943, 24987, 25024, 25057, 25116, 25135.
