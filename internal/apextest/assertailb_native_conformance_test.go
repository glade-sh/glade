package apextest

import "testing"

// Families captured in one scratch org for the corpus assertion long tail
// (second pass). Each family has an org.tsv from native Salesforce
// (anonymous and isTest).

func TestSOQLParentTextIDBindNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "soql_parent_text_id_bind", "TextIdBindProbeTest", "62.0", "67.0")
}

func TestIDLetterStringsNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "id_letter_strings", "IdLetterProbeTest", "50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0")
}

func TestPermsetAssignmentInvalidIDNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "permset_assignment_invalid_id", "PsaInvalidProbeTest", "62.0", "67.0")
}

func TestSetupEntityQueriesNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "setup_entity_queries", "SetupEntityProbeTest", "62.0", "67.0")
}

func TestLoadDataTriggerChunksNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "load_data_trigger_chunks", "LoadDataChunkProbeTest", "62.0", "67.0")
}

func TestSchemaTokenHashNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "schema_token_hash", "SchemaTokenHashProbeTest", "62.0", "67.0")
}
