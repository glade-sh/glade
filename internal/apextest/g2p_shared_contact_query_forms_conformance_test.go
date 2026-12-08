package apextest

import "testing"

// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:2 @IsTest/runAs 50.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:3 @IsTest/runAs 50.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:4 @IsTest/runAs 51.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:5 @IsTest/runAs 51.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:6 @IsTest/runAs 52.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:7 @IsTest/runAs 52.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:8 @IsTest/runAs 53.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:9 @IsTest/runAs 53.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:10 @IsTest/runAs 54.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:11 @IsTest/runAs 54.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:12 @IsTest/runAs 55.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:13 @IsTest/runAs 55.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:14 @IsTest/runAs 56.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:15 @IsTest/runAs 56.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:16 @IsTest/runAs 57.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:17 @IsTest/runAs 57.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:18 @IsTest/runAs 58.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:19 @IsTest/runAs 58.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:20 @IsTest/runAs 59.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:21 @IsTest/runAs 59.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:22 @IsTest/runAs 60.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:23 @IsTest/runAs 60.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:24 @IsTest/runAs 61.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:25 @IsTest/runAs 61.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:26 @IsTest/runAs 62.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:27 @IsTest/runAs 62.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:28 @IsTest/runAs 63.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:29 @IsTest/runAs 63.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:30 @IsTest/runAs 64.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:31 @IsTest/runAs 64.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:32 @IsTest/runAs 65.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:33 @IsTest/runAs 65.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:34 @IsTest/runAs 66.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:35 @IsTest/runAs 66.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:36 @IsTest/runAs 67.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:37 @IsTest/runAs 67.0
// NATIVE neighbors-compareEditRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:38 @IsTest/runAs 68.0
// NATIVE neighbors-compareRows internal/apextest/testdata/conformance/g2p_shared_contact_query_forms/org.tsv:39 @IsTest/runAs 68.0
func TestG2PSharedContactQueryFormsNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "g2p_shared_contact_query_forms", "FilteredContactTest", []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}, 2)
}
