package apextest

import "testing"

// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:2 @IsTest/runAs 50.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:3 @IsTest/runAs 50.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:4 @IsTest/runAs 51.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:5 @IsTest/runAs 51.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:6 @IsTest/runAs 52.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:7 @IsTest/runAs 52.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:8 @IsTest/runAs 53.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:9 @IsTest/runAs 53.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:10 @IsTest/runAs 54.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:11 @IsTest/runAs 54.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:12 @IsTest/runAs 55.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:13 @IsTest/runAs 55.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:14 @IsTest/runAs 56.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:15 @IsTest/runAs 56.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:16 @IsTest/runAs 57.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:17 @IsTest/runAs 57.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:18 @IsTest/runAs 58.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:19 @IsTest/runAs 58.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:20 @IsTest/runAs 59.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:21 @IsTest/runAs 59.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:22 @IsTest/runAs 60.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:23 @IsTest/runAs 60.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:24 @IsTest/runAs 61.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:25 @IsTest/runAs 61.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:26 @IsTest/runAs 63.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:27 @IsTest/runAs 63.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:28 @IsTest/runAs 64.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:29 @IsTest/runAs 64.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:30 @IsTest/runAs 65.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:31 @IsTest/runAs 65.0
// NATIVE baseline-compareEditRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:32 @IsTest/runAs 66.0
// NATIVE baseline-compareRows internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:33 @IsTest/runAs 66.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:34 @IsTest/runAs 50.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:35 @IsTest/runAs 51.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:36 @IsTest/runAs 52.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:37 @IsTest/runAs 53.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:38 @IsTest/runAs 54.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:39 @IsTest/runAs 55.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:40 @IsTest/runAs 56.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:41 @IsTest/runAs 57.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:42 @IsTest/runAs 58.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:43 @IsTest/runAs 59.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:44 @IsTest/runAs 60.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:45 @IsTest/runAs 61.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:46 @IsTest/runAs 63.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:47 @IsTest/runAs 64.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:48 @IsTest/runAs 65.0
// NATIVE group membership removal internal/apextest/testdata/conformance/g2p_filtered_contact_versions/org.tsv:49 @IsTest/runAs 66.0
func TestG2PFilteredContactVersionsNativeConformance(t *testing.T) {
	runNativeObservationProject(t, "g2p_filtered_contact_versions", "FilteredContactTest", []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "63.0", "64.0", "65.0", "66.0"}, 3)
}
