# Automatically created ContentAsset labels

On November 25, 2026, five saved Apex test classes at APIs 50.0, 58.0,
62.0, 67.0 and 68.0 each inserted three initial ContentVersion records
with IsAssetEnabled set. They selected DeveloperName and MasterLabel
from each ContentAsset by ContentDocumentId. Both fields held the same
value for a title with a space, a title with a hyphen and plus sign,
and a repeated title that received a numeric suffix.

Execute Anonymous used the same source shape and rolled back before
emitting the observation. The harness could not verify the
ContentDocumentLink residue baseline because that object requires a
document-specific filter. Those rows are retained with the harness's
taint marker. The scratch org was deleted and its removal verified.

The sources, observations and run facts are in
`internal/apextest/testdata/conformance/content_asset_master_label`.
