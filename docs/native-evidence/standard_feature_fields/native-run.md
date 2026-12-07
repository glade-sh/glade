# Native run: standard fields that only some org shapes describe

Question: the Object Reference lists about 1,300 standard fields added between
API 62 and 68 that Glade's embedded describe catalog lacked. The earlier sample
capture (`object-fields-sample`) found ten of them absent at 62.0 and 68.0 in a
clean org, so they depend on org features, not on the caller's API version.
Which scratch-definition feature enables each?

Orgs (fresh scratch orgs on the campaign Dev Hubs, deleted and verified gone; no
ids, usernames or aliases kept):
- Baseline: one Enterprise org with no feature.
- Four multi-feature orgs: a platform spread (about 30 features plus order,
  quote, opportunity-team, account-team, territory, forecasting, contract,
  entitlement, omni-channel, product and email-to-case settings), the
  Einstein/Wave trio, Pardot/Chatbot/Field Service/B2BCommerce, and an
  industries spread (PublicSectorAccess, HealthCloudAddOn, CommunicationsCloud,
  MediaCloud, DigitalLending, EmployeeExperience, IndustriesActionPlan with
  Communities, Sites, ServiceCloud and MultiCurrency).
- Sixty-odd one-purpose attribution orgs: each feature alone, each setting alone,
  and a handful of pairs (an industry feature with Communities, Sites and
  ServiceCloud; an industry feature with MultiCurrency; the territory, forecast,
  opportunity-team and account-team settings together).
- Each org's describes were exported at API 67.0. The baseline and the four
  multi-feature orgs were also exported at API 62.0.

Method: the export covers the 5,330 objects of the embedded catalog. A field
counts as new when no catalog object lists it. The reviewed sanitizer
(`sanitize-standard-describe-catalog.mjs`, with the public picklist allowlist)
ran over the union of the exports. A picklist keeps its list only when every
value is allowlisted. A field the baseline org describes is not a feature field and is not stored.
Otherwise its groups are the feature or setting names of the attribution orgs that describe it, minus any group that contains
another listed group. A multi-feature group appears only where an org with
exactly those features described the field.

Per-version run (every API version 50.0 to 68.0): one fresh org per feature group
(17 orgs: the no-feature baseline, HealthCloudAddOn, DigitalLending,
PublicSectorAccess, MediaCloud, IndustriesActionPlan, DocumentChecklist,
EmployeeExperience, CommunicationsCloud, EventLogFile, Pardot, OrderManagement,
LiveMessage, Communities with B2BCommerce, DigitalLending with MultiCurrency, the
omni-channel setting and the territory, forecast, opportunity-team and
account-team settings together). Each org described the 84 affected objects at
each version by changing only `/services/data/vNN.0` (19 composite-batch sweeps
per org). A field is present at an API version when that org's describe lists it.

Results (`internal/storage/testdata/standard_feature_fields/feature_fields.tsv`,
columns `since`, `until` and `versions`, one bit per API version 50.0 to 68.0):
- 912 fields on 84 objects are stored: 759 that feature groups switch on and 153
  baseline fields that the no-feature org describes. They are the fields no stub
  overlay or generated schema supplies, plus the baseline catalog refresh.
- Membership is contiguous for every field. First version (`since`): 50.0 for 105
  fields, then 51.0 17, 52.0 36, 53.0 31, 54.0 45, 55.0 21, 56.0 48, 57.0 66, 58.0
  55, 59.0 22, 60.0 50, 61.0 32, 62.0 32, 63.0 22, 64.0 28, 65.0 40, 66.0 42, 67.0
  220 (68.0 adds none). No field ends inside
  the window. Of the 153 baseline fields, 136 start after 50.0.
- The `versions` column records REST describe membership. Those rows do not establish Apex describe or query behavior, and are not promoted into the shared Apex `fieldVersions` map.
- Largest groups: HealthCloud (273 fields), DigitalLending (204), OrderManagement
  (56), EventLogFile (33), PublicSectorAccess (32), Pardot (23), the Territory2,
  Forecasts, OpportunityTeam and AccountTeams settings together (14), and fields
  that any of HealthCloud, PublicSectorAccess, DigitalLending, MediaCloud,
  IndustriesActionPlan or DocumentChecklist enables. Three fields have alternative
  groups whose version bits differ; the stored bits are the union.
- The new Profile, PermissionSet, MutingPermissionSet, PermissionSetLicense and
  UserPermissionAccess permission fields (124 feature-enabled and 23 baseline each)
  are tied to the industry features or the baseline.
- Edition split of the 153 baseline fields: one fresh plain Developer-edition org with
  no features described the 24 affected objects at every API 50.0 to 68.0. It
  describes 148 of the 153, with the same version bits as the Enterprise baseline.
  The other five are Enterprise-only: `PermissionsViewProductLimits` on Profile,
  PermissionSet and MutingPermissionSet, `MaximumPermissionsViewProductLimits` on
  PermissionSetLicense, and `PermissionsViewProductLimits` on UserPermissionAccess.
  The tsv `developer` column records the split. The five are listed under
  `plain_developer_absent`, so the plain Developer shape does not hold them.
- Version-round correction: the first run of the omni-channel, territory/forecast/team,
  B2BCommerce and DigitalLending+MultiCurrency orgs was corrupted when two runs
  shared an alias and one deleted the org mid-export (404s at high versions). I
  discarded those four exports, re-created the four orgs and re-exported; the other
  thirteen had no errors and no object that disappeared at a higher version. The
  corrected data adds one stored field (PendingServiceRouting.ScheduledRoutingDateTime
  with the omni-channel setting) and removes the 18 spurious end versions.
- Reviewed labels and sanitizer (glade-tools pull request 373, merged): for each of
  the 15 groups that own stored fields I created two fresh Enterprise scratch orgs on
  two different hubs, with different org names and usernames and different settings
  (the second adds `languageSettings.enableTranslationWorkbench`, so
  `--settings-differ` is true), described the group's objects at 67.0 (en_US), and ran
  `generate-reviewed-standard-labels.mjs` on the pair. The generated documents are
  stored gzipped under `internal/storage/testdata/standard_feature_fields/reviewed_labels/`.
  Each group's A export then went through `sanitize-standard-describe-catalog.mjs` with
  `--reviewed-labels` and its sha256 pin, and the stored describes were rebuilt from
  that sanitized output only (a picklist keeps its list only when the sanitizer kept
  every value). Provenance (labels kept per group; the document sha256 is the pin, the
  file sha256 is of the stored `.json.gz`):

| group | labels | document sha256 | file sha256 |
| --- | --- | --- | --- |
| B2B | 44 | `06f2ed8d0fbd3c14f2a219501222522236969e381883edf4ed5cc61b0b800b55` | `8b8da3c38b5a67261b55314e2796b6e25cd61b55dec8d750ef413572ea2cb741` |
| CommunicationsCloud | 356 | `7a8b60f8985f32e64a164af5caae8f4c587d36acecef613bc8f91e50c13b6a1b` | `124c3483119060d8983847c40aaefdaad71add5c4d07d09188dea354af5947a8` |
| DLMC | 179 | `2d241b087b1574c5eb94be26aef5076bc47dbb23d40c59823af44e2cd05440d5` | `0d0bd83ec737b536b622f903988b58c86e21eef6eaef1827655d7ce828434846` |
| DigitalLending | 2637 | `774c091e13496846eaab5740c6c7fa4d0592cf41af8f3cc5703a82f7eaa102e7` | `39d786c998c29bff748490274f2d642b9af5f81737338ffbd954a0b9fa036797` |
| EmployeeExperience | 2008 | `c3ecb2498175ae9e2155a2532fd77131e39fdd64e0d45a7a827695417babe6bd` | `186f1118b70e2e871c8ce325e5de400e2d621b5b5fb1721b34825e8acf3cb219` |
| EventLogFile | 2930 | `4c4beb608a62c83ac803805e91b08a37ce6bdcd452b3457002fae12b5240d3cd` | `275a7c6d9eef1ed180965b2645d969823beca846310d14bbab09899f10c72863` |
| HealthCloudAddOn | 3266 | `9e6249b4987d283d7c78daef856fa56682ea2215a53d8a9dfeb9b1b810c3ab87` | `b958afc14e5397ec9f4f2749345e9c2a85d00313538fa2ea9c2bcadd72510776` |
| LiveMessage | 184 | `dc0fd2464b8bdb4f0b4fa26984594b53a9c8bddc3b698525f773595d69b67d63` | `b7cee56cd023464d5c350d33440c2621e900be8d50d16ffdf481a77c3b518b9b` |
| MediaCloud | 2028 | `aad3158dda730035f1417bf7f6cbc994fa30972a681e13acde6249285f3538d3` | `7d3db82a2e44ce738987a798ad9af24eed22e2891814da14361e84b800dc5fc2` |
| N | 3367 | `ed7496e08bd5df6766f194ff9d31e506b3358ec2b81ebf07daf3411acc2bd338` | `fac2bdee52549d0d2b2e9388cbb0e178c8f6d77c45dc185479105f367bd6aced` |
| OrderManagement | 2856 | `0f089a5f0e516b65f5efafff2e309eb63e5624e011b0e4215d6de2319eecf511` | `4f8d220051d55c138c6919a5d5ffcbbdd3830ccc53549bc4df048dbbb4a6b016` |
| Pardot | 2229 | `0ea0e1d3d5555f82aafff2208cad593ab3b00dc188c7c375f71c3e9b033a5a8a` | `6c35b07253c636c5b69a4481dd09f1713b593f3102a16546aebb5f1b9eb53e67` |
| PublicSectorAccess | 2167 | `e5a98428350194865e17c8155a1b957886abd1777a0a12d325231995a75b752f` | `80eeac6b3d8a1962c0fed861f69549e65ce2922f1f3991f9afd670ac53eeb50a` |
| omni | 114 | `07e3352429b5442d8c2a699024f7f809842bb123b8fd9f4a680ace7dc42f0949` | `6bb55467a3aa18512e4b67fb32d898899d9563461d8712b58d260a380812f3a3` |
| terr | 2367 | `fd10e4771873eebb1021e67dc8a84ee6e515654546bd74ca1d0dae19b85a52fd` | `be6589ce4e23b5794eed6b69cd811162bfef55a598b4c1205fb2bcfa99659491` |

  Result for the stored fields: all 912 field labels and all 253 picklist-entry labels
  were kept via the reviewed files, and none dropped (1,165 kept, 0 dropped). Picklist
  values bind to their exact slot the same way (glade-tools pull request 374 lets the
  sanitizer keep a value the reviewed file binds): nine picklists that earlier lost
  their value list now keep the full native list (Asset.ConsequenceOfFailure,
  Asset.DigitalAssetStatus, AuthSession.LoginSubType, FlowRecordVersion.AccessType,
  ListEmail.SentVia, LoginAsEvent.PolicyOutcome, Product2.ConfigureDuringSale,
  ProductCatalog.CatalogType, Waitlist.Type). Over the whole group exports the
  sanitizer dropped 1,197 labels and 206 picklist values, and kept 24,453 labels and
  131 picklist values via the reviewed files; those other fields are not stored. The
  sanitizer also dropped `defaultValue` on 23 and `inlineHelpText` on 5 stored fields,
  so no default or help text from an org is stored.
- The public picklist allowlist `internal/storage/testdata/standard_picklist_values.json.gz`
  held 10 values the sanitizer rejects as custom entities or placeholders: `Knowledge__Feed`,
  `Knowledge__ViewStat`, `Knowledge__VoteStat`, `Knowledge__ka`, `Knowledge__kav`,
  `Tab.Knowledge__kav`, one `__MISSING LABEL__ ... ExceptionType` string, `article__Share`,
  `article__ViewStat` and `article__VoteStat`. They are removed through
  `scripts/generate-standard-picklist-allowlist.py --refilter` (the generator now applies
  the same filter), and `TestStandardPicklistAllowlistHoldsNoCustomOrPlaceholderValues`
  guards the file. The broad catalog carried 44 picklist entries with those 10 values (the Knowledge article entity names in `SobjectType`-style lists and the placeholder), so `scripts/remove-custom-entity-picklist-values.py` strips them from the catalog; the catalog-wide picklist test now accepts a value only when it is on the allowlist or bound by a reviewed-labels document. The API 68 describe sidecar records the allowlist file digest as a source, so that digest was updated.


Not stored (608 fields), for follow-up:
- 493 fields the stub overlay or generated schema already supplies, so every org
  shape sees them today. The no-feature org lacks them. Gating them hides fields
  that exist now and moves the plain Developer and uncaptured-shape digests, so it
  needs its own shape-by-shape capture.
- 78 fields that only the seven-industry org described (no smaller group).
- 23 fields that no org attribution isolated: Promotion (commerce promotions),
  four Network options, three Feed `NetworkScope`/`Visibility` pairs and
  DiagnosticSummary.ReportAttachmentId.
- 5 `PermissionsCreateReductionOrder` fields that the order setting enables;
  Glade has no scratch feature for `orderSettings.enableOrders`.
- 5 fields the standard field policy already captures (Account.IsActive, three
  Asset fields, PricebookEntry.ProductSellingModelId).
- 2 `Id` fields and 2 fields whose reference target (PardotTenant,
  FlowOrchestrationInstRelaObj) is not a known standard object; the reference-only
  guard needs a capture per new name.
- Provisioning limits (exact scratch-definition errors). Create rejected 57 guessed
  names with `<name> is not a valid Features value`: Surveys, LeadScoring,
  OmniChannel, WorkDotCom, ActionPlans, IdentityVerification, ExternalSharing,
  InterestTagging, Quotes, Territory2, AccountTeams, Forecasts, OpportunityTeam,
  OpportunitySplits, Commerce, CommerceB2C, EinsteinBuilder,
  FinancialServicesCommunity, AccountingSubledgerAddOn, AIAttributionAccess,
  AgentforceServiceAgent, DataCloud, EinsteinGPTForSales, Fleet, ServiceCatalog,
  AppointmentScheduling, LoyaltyManagement, RevenueCloud, Billing,
  SubscriptionManagement, ConsumerGoodsCloud, FinancialServicesCloud,
  ManufacturingCloud, EnergyAndUtilities, NetZeroCloud, AutomotiveCloud,
  InsuranceCloud, LifeSciences, Education, NonprofitCloud, Wealth, Mortgage,
  ESignatureAndDocumentGeneration, Scheduler, ContactCenter, VoiceCall, Telephony,
  UnifiedKnowledge, MessagingForInAppAndWeb, EnhancedMessaging, SocialStudio, Prm,
  PartnerRelationshipManagement, Experience, `Salesforce Maps`, GenerativeAI and
  PermissionSetLicense. The territory, forecast, team and quote names are settings
  (`territory2Settings` and the like), which the orgs enabled that way. Fields that
  only those products enable (for example Financial Services Cloud or Education
  objects) stay uncaptured: no scratch feature provisions them.
  `FieldService` returned `The feature value FieldService requires a quantity`
  (`FieldService:1` works). `B2BCommerce` returned `To use B2BCommerce, enable
  COMMUNITIES`. `SiteDotCom` alone and the full spread of 44 features failed at signup with `An unknown server error
  occurred` or `A fatal signup error occurred`; the features were split across
  orgs. The `pardotSettings.enablePardotAppV1Enabled` setting failed to deploy and
  was dropped.

SPLIT REST describe per-group version masks. The capture omits the identities
and individual masks of the three divergent fields, so no per-group mask is
stored. All 106 alternative-group fields follow the union in every enabling
group, as on the integration base: of 2,014 field/version decisions, the 621
union zeros are absence in every group and omit the field, and the 1,393 union
ones are presence in at least one group and keep it, whether the catalog or the
project supplies the field. At most three fields can therefore be described in a
group that natively lacks them at some version. Storing per-group masks requires
a capture that keeps the field, group and API version of each result.

Reproduce: export each org's describes at the API versions above, join them, run
the sanitizer, then `scripts/apply-standard-feature-field-supplement.py` and the
pack, field-order and reference-only generators in `docs/STANDARD_OBJECT_SCHEMA.md`.
The sanitizer is glade-tools `scripts/sanitize-standard-describe-catalog.mjs`
(glade-tools pull request 373).

### Pending capture for the three divergent fields

Select the 106 rows of `feature_fields.tsv` whose `groups` column contains `|`.
Split that column on `|` and collect the fields for each (group, object) pair.
Use one Enterprise scratch org per group. Provision `HealthCloud` with
`HealthCloudAddOn` and `B2BCommerce+Communities` with both features.
Use a same-org named credential called `SelfOrg` for the capture user.

Run [group-rest-describe.apex](group-rest-describe.apex) as anonymous Apex once per pair and API from 50.0 through 68.0. Set the
first four variables from the TSV and the requested API. The example selects
the Account row for HealthCloud at 52.0.

| Group in the TSV | Scratch-definition features |
| --- | --- |
| B2BCommerce+Communities | B2BCommerce, Communities |
| CommunicationsCloud | CommunicationsCloud |
| DigitalLending | DigitalLending |
| DocumentChecklist | DocumentChecklist |
| HealthCloud | HealthCloudAddOn |
| IndustriesActionPlan | IndustriesActionPlan |
| MediaCloud | MediaCloud |
| OrderManagement | OrderManagement |
| PublicSectorAccess | PublicSectorAccess |

Keep the five values from each successful observation to recover individual
group masks. Discard runs with failed assertions or callout errors.
Compare the 19 observations for each field across its enabling groups and check
their bitwise union against the stored version mask.
