# Partner flag on Account update

On 2026-12-01, one Developer scratch org used the Communities configuration from the partner Account activation fixture. Each test ran as an administrator with an internal role who owned the Accounts and Contacts. Data was isolated per request. The Dev Hub confirmed deletion with a Deleted signup and zero matching active scratch orgs. [Fixture and captured rows](../../../internal/apextest/testdata/conformance/partner_account_activation/updates)

## Test route

The Metadata API deployed the class at 62.0 and 67.0 with the major version appended to its name. A Tooling query verified the stored class version. Each case and repetition used a separate POST to `/services/data/v{api}/tooling/runTestsSynchronous` with matching class and endpoint versions, JSON request and response headers, and the following request body.

```json
{"tests":[{"className":"<versioned class>","testMethods":["<method>"]}],"skipCodeCoverage":true}
```

The control succeeded four times. Each measurement reports its observations through an intentional final assertion after checking persisted data. HTTP 200 and one test run are expected in both cases. The response Content-Type, scrubbed JSON body and UTC completion time appear in each org.tsv row. Class and log IDs are replaced by `[id]`. CPU milliseconds, per-test and total elapsed times, generated IDs, and timestamps vary. Method names and stack locations are retained. The API 62 timing methods ran before a two-line expansion in the unrelated stale-copy method. Both recorded stale-copy runs at each API used the checked-in field assignment.

## CPU budget

The single-update methods save 1, 50 or 200 Accounts with 0, 1 or 20 internally owned Contacts each. Every update changes Name. Activation methods also set IsPartner to true. Setup finishes before Test.startTest(). The observation records the CPU delta in milliseconds, the CPU limit before DML and the limit afterward. All 80 timing observations had a 10,000 ms limit and a limit delta of zero.

Repeated timings varied even with identical data. For 200 activations with no Contacts at API 62, the runs measured 194 / 242 ms. With 4,000 Contacts, they measured 192 / 206 ms. These ranges overlap. A fixed charge per Contact cannot be resolved from these measurements.

The budget check replays 20 successive updates of ten distinct Accounts each in one test transaction with 4,000 Contacts. Every batch must finish, all 200 Names and partner flags must persist, and measured CPU must stay below the captured limit. Both repetitions in milliseconds follow.

| API | Name only | Name and activation |
| --- | --- | --- |
| 62.0 | 291 / 285 | 256 / 245 |
| 67.0 | 296 / 255 | 268 / 282 |

## Stale queried flag

At both APIs, each repetition queried false, activated the Account through a separate instance, and verified true in storage. Setting only Name on the stale instance saved the new Name and preserved IsPartner=true.

## API 50.0 through 68.0

A second Developer scratch org used the same Communities definition and Apex fixture. Each of the 19 deployments stored the class at the requested API version, verified by Tooling query. Each method ran twice in separate synchronous requests to its matching versioned endpoint. The first response completed at 2026-12-02 03:41:38 UTC and the last at 2026-12-02 05:27:30 UTC. After the sweep, the Dev Hub reported a Deleted signup and zero matching active scratch orgs.

All 38 controls passed. All 38 stale-copy observations reported `stale|saved|After|true`. All 760 timing runs reached the observation after the persisted-row assertion, finished under the 10,000 ms budget, and reported 10,000 ms before and after DML. Repetitions 3 and 4 at APIs 62.0 and 67.0 extend the earlier observations. The other APIs use repetitions 1 and 2.

The table cites the 44 new rows per API and gives the CPU deltas for the two 20-batch methods in milliseconds.

| API | Native rows | Name only (ms) | Name and activation (ms) |
| --- | --- | --- | --- |
| 50.0 | [90–133](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L90-L133) | 183 / 203 | 257 / 210 |
| 51.0 | [134–177](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L134-L177) | 221 / 241 | 240 / 219 |
| 52.0 | [178–221](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L178-L221) | 211 / 233 | 216 / 188 |
| 53.0 | [222–265](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L222-L265) | 225 / 224 | 238 / 242 |
| 54.0 | [266–309](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L266-L309) | 206 / 220 | 233 / 217 |
| 55.0 | [310–353](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L310-L353) | 255 / 212 | 285 / 216 |
| 56.0 | [354–397](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L354-L397) | 277 / 203 | 237 / 211 |
| 57.0 | [398–441](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L398-L441) | 204 / 200 | 195 / 245 |
| 58.0 | [442–485](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L442-L485) | 202 / 207 | 231 / 227 |
| 59.0 | [486–529](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L486-L529) | 206 / 214 | 258 / 216 |
| 60.0 | [530–573](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L530-L573) | 256 / 194 | 235 / 229 |
| 61.0 | [574–617](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L574-L617) | 219 / 196 | 227 / 216 |
| 62.0 | [618–661](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L618-L661) | 267 / 260 | 289 / 295 |
| 63.0 | [662–705](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L662-L705) | 219 / 267 | 215 / 297 |
| 64.0 | [706–749](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L706-L749) | 240 / 282 | 308 / 279 |
| 65.0 | [750–793](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L750-L793) | 260 / 225 | 313 / 283 |
| 66.0 | [794–837](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L794-L837) | 276 / 300 | 236 / 246 |
| 67.0 | [838–881](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L838-L881) | 220 / 234 | 288 / 261 |
| 68.0 | [882–925](../../../internal/apextest/testdata/conformance/partner_account_activation/updates/org.tsv#L882-L925) | 218 / 205 | 223 / 232 |
