package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:2 anonymous 50.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:3 @IsTest 50.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:4 anonymous 50.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:5 @IsTest 50.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:6 anonymous 50.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:7 @IsTest 50.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:8 anonymous 50.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:9 @IsTest 50.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:10 anonymous 50.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:11 @IsTest 50.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:12 anonymous 51.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:13 @IsTest 51.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:14 anonymous 51.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:15 @IsTest 51.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:16 anonymous 51.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:17 @IsTest 51.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:18 anonymous 51.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:19 @IsTest 51.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:20 anonymous 51.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:21 @IsTest 51.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:22 anonymous 52.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:23 @IsTest 52.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:24 anonymous 52.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:25 @IsTest 52.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:26 anonymous 52.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:27 @IsTest 52.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:28 anonymous 52.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:29 @IsTest 52.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:30 anonymous 52.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:31 @IsTest 52.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:32 anonymous 53.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:33 @IsTest 53.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:34 anonymous 53.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:35 @IsTest 53.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:36 anonymous 53.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:37 @IsTest 53.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:38 anonymous 53.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:39 @IsTest 53.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:40 anonymous 53.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:41 @IsTest 53.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:42 anonymous 54.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:43 @IsTest 54.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:44 anonymous 54.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:45 @IsTest 54.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:46 anonymous 54.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:47 @IsTest 54.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:48 anonymous 54.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:49 @IsTest 54.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:50 anonymous 54.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:51 @IsTest 54.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:52 anonymous 55.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:53 @IsTest 55.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:54 anonymous 55.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:55 @IsTest 55.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:56 anonymous 55.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:57 @IsTest 55.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:58 anonymous 55.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:59 @IsTest 55.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:60 anonymous 55.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:61 @IsTest 55.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:62 anonymous 56.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:63 @IsTest 56.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:64 anonymous 56.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:65 @IsTest 56.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:66 anonymous 56.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:67 @IsTest 56.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:68 anonymous 56.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:69 @IsTest 56.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:70 anonymous 56.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:71 @IsTest 56.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:72 anonymous 57.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:73 @IsTest 57.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:74 anonymous 57.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:75 @IsTest 57.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:76 anonymous 57.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:77 @IsTest 57.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:78 anonymous 57.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:79 @IsTest 57.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:80 anonymous 57.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:81 @IsTest 57.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:82 anonymous 58.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:83 @IsTest 58.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:84 anonymous 58.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:85 @IsTest 58.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:86 anonymous 58.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:87 @IsTest 58.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:88 anonymous 58.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:89 @IsTest 58.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:90 anonymous 58.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:91 @IsTest 58.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:92 anonymous 59.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:93 @IsTest 59.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:94 anonymous 59.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:95 @IsTest 59.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:96 anonymous 59.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:97 @IsTest 59.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:98 anonymous 59.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:99 @IsTest 59.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:100 anonymous 59.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:101 @IsTest 59.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:102 anonymous 60.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:103 @IsTest 60.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:104 anonymous 60.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:105 @IsTest 60.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:106 anonymous 60.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:107 @IsTest 60.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:108 anonymous 60.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:109 @IsTest 60.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:110 anonymous 60.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:111 @IsTest 60.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:112 anonymous 61.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:113 @IsTest 61.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:114 anonymous 61.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:115 @IsTest 61.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:116 anonymous 61.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:117 @IsTest 61.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:118 anonymous 61.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:119 @IsTest 61.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:120 anonymous 61.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:121 @IsTest 61.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:122 anonymous 62.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:123 @IsTest 62.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:124 anonymous 62.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:125 @IsTest 62.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:126 anonymous 62.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:127 @IsTest 62.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:128 anonymous 62.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:129 @IsTest 62.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:130 anonymous 62.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:131 @IsTest 62.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:132 anonymous 63.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:133 @IsTest 63.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:134 anonymous 63.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:135 @IsTest 63.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:136 anonymous 63.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:137 @IsTest 63.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:138 anonymous 63.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:139 @IsTest 63.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:140 anonymous 63.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:141 @IsTest 63.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:142 anonymous 64.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:143 @IsTest 64.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:144 anonymous 64.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:145 @IsTest 64.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:146 anonymous 64.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:147 @IsTest 64.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:148 anonymous 64.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:149 @IsTest 64.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:150 anonymous 64.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:151 @IsTest 64.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:152 anonymous 65.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:153 @IsTest 65.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:154 anonymous 65.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:155 @IsTest 65.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:156 anonymous 65.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:157 @IsTest 65.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:158 anonymous 65.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:159 @IsTest 65.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:160 anonymous 65.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:161 @IsTest 65.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:162 anonymous 66.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:163 @IsTest 66.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:164 anonymous 66.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:165 @IsTest 66.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:166 anonymous 66.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:167 @IsTest 66.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:168 anonymous 66.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:169 @IsTest 66.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:170 anonymous 66.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:171 @IsTest 66.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:172 anonymous 67.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:173 @IsTest 67.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:174 anonymous 67.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:175 @IsTest 67.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:176 anonymous 67.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:177 @IsTest 67.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:178 anonymous 67.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:179 @IsTest 67.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:180 anonymous 67.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:181 @IsTest 67.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:182 anonymous 68.0
// NATIVE ControlledByParent Assign rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:183 @IsTest 68.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:184 anonymous 68.0
// NATIVE ControlledByParent Qualified rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:185 @IsTest 68.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:186 anonymous 68.0
// NATIVE ControlledByParent Ctor rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:187 @IsTest 68.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:188 anonymous 68.0
// NATIVE ControlledByParent Indexed rejected internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:189 @IsTest 68.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:190 anonymous 68.0
// NATIVE ControlledByParent Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:191 @IsTest 68.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:192 anonymous 50.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:193 @IsTest 50.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:194 anonymous 50.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:195 @IsTest 50.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:196 anonymous 50.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:197 @IsTest 50.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:198 anonymous 50.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:199 @IsTest 50.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:200 anonymous 50.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:201 @IsTest 50.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:202 anonymous 51.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:203 @IsTest 51.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:204 anonymous 51.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:205 @IsTest 51.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:206 anonymous 51.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:207 @IsTest 51.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:208 anonymous 51.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:209 @IsTest 51.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:210 anonymous 51.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:211 @IsTest 51.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:212 anonymous 52.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:213 @IsTest 52.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:214 anonymous 52.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:215 @IsTest 52.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:216 anonymous 52.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:217 @IsTest 52.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:218 anonymous 52.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:219 @IsTest 52.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:220 anonymous 52.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:221 @IsTest 52.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:222 anonymous 53.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:223 @IsTest 53.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:224 anonymous 53.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:225 @IsTest 53.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:226 anonymous 53.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:227 @IsTest 53.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:228 anonymous 53.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:229 @IsTest 53.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:230 anonymous 53.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:231 @IsTest 53.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:232 anonymous 54.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:233 @IsTest 54.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:234 anonymous 54.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:235 @IsTest 54.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:236 anonymous 54.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:237 @IsTest 54.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:238 anonymous 54.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:239 @IsTest 54.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:240 anonymous 54.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:241 @IsTest 54.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:242 anonymous 55.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:243 @IsTest 55.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:244 anonymous 55.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:245 @IsTest 55.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:246 anonymous 55.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:247 @IsTest 55.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:248 anonymous 55.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:249 @IsTest 55.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:250 anonymous 55.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:251 @IsTest 55.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:252 anonymous 56.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:253 @IsTest 56.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:254 anonymous 56.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:255 @IsTest 56.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:256 anonymous 56.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:257 @IsTest 56.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:258 anonymous 56.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:259 @IsTest 56.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:260 anonymous 56.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:261 @IsTest 56.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:262 anonymous 57.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:263 @IsTest 57.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:264 anonymous 57.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:265 @IsTest 57.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:266 anonymous 57.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:267 @IsTest 57.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:268 anonymous 57.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:269 @IsTest 57.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:270 anonymous 57.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:271 @IsTest 57.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:272 anonymous 58.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:273 @IsTest 58.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:274 anonymous 58.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:275 @IsTest 58.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:276 anonymous 58.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:277 @IsTest 58.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:278 anonymous 58.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:279 @IsTest 58.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:280 anonymous 58.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:281 @IsTest 58.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:282 anonymous 59.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:283 @IsTest 59.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:284 anonymous 59.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:285 @IsTest 59.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:286 anonymous 59.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:287 @IsTest 59.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:288 anonymous 59.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:289 @IsTest 59.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:290 anonymous 59.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:291 @IsTest 59.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:292 anonymous 60.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:293 @IsTest 60.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:294 anonymous 60.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:295 @IsTest 60.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:296 anonymous 60.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:297 @IsTest 60.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:298 anonymous 60.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:299 @IsTest 60.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:300 anonymous 60.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:301 @IsTest 60.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:302 anonymous 61.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:303 @IsTest 61.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:304 anonymous 61.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:305 @IsTest 61.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:306 anonymous 61.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:307 @IsTest 61.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:308 anonymous 61.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:309 @IsTest 61.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:310 anonymous 61.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:311 @IsTest 61.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:312 anonymous 62.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:313 @IsTest 62.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:314 anonymous 62.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:315 @IsTest 62.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:316 anonymous 62.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:317 @IsTest 62.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:318 anonymous 62.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:319 @IsTest 62.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:320 anonymous 62.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:321 @IsTest 62.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:322 anonymous 63.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:323 @IsTest 63.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:324 anonymous 63.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:325 @IsTest 63.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:326 anonymous 63.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:327 @IsTest 63.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:328 anonymous 63.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:329 @IsTest 63.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:330 anonymous 63.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:331 @IsTest 63.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:332 anonymous 64.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:333 @IsTest 64.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:334 anonymous 64.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:335 @IsTest 64.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:336 anonymous 64.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:337 @IsTest 64.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:338 anonymous 64.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:339 @IsTest 64.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:340 anonymous 64.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:341 @IsTest 64.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:342 anonymous 65.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:343 @IsTest 65.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:344 anonymous 65.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:345 @IsTest 65.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:346 anonymous 65.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:347 @IsTest 65.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:348 anonymous 65.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:349 @IsTest 65.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:350 anonymous 65.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:351 @IsTest 65.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:352 anonymous 66.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:353 @IsTest 66.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:354 anonymous 66.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:355 @IsTest 66.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:356 anonymous 66.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:357 @IsTest 66.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:358 anonymous 66.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:359 @IsTest 66.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:360 anonymous 66.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:361 @IsTest 66.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:362 anonymous 67.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:363 @IsTest 67.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:364 anonymous 67.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:365 @IsTest 67.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:366 anonymous 67.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:367 @IsTest 67.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:368 anonymous 67.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:369 @IsTest 67.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:370 anonymous 67.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:371 @IsTest 67.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:372 anonymous 68.0
// NATIVE Private Assign accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:373 @IsTest 68.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:374 anonymous 68.0
// NATIVE Private Qualified accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:375 @IsTest 68.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:376 anonymous 68.0
// NATIVE Private Ctor accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:377 @IsTest 68.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:378 anonymous 68.0
// NATIVE Private Indexed accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:379 @IsTest 68.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:380 anonymous 68.0
// NATIVE Private Control accepted internal/apextest/testdata/conformance/g2p_account_share_field_writes/org.tsv:381 @IsTest 68.0
func TestAccountShareFieldWriteRoutesNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "g2p_account_share_field_writes")
	table := func(file string) []string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	}
	sources := map[string]string{}
	for _, line := range table("cases.tsv") {
		name, body, ok := strings.Cut(line, "\t")
		if !ok {
			t.Fatal(line)
		}
		sources[name] = body
	}
	for _, line := range table("org.tsv") {
		row := strings.Split(line, "\t")
		if len(row) != 5 {
			t.Fatal(line)
		}
		t.Run(strings.Join(row[:4], "/"), func(t *testing.T) {
			model, api, route, body := row[0], row[1], row[2], sources[row[3]]
			if body == "" {
				t.Fatal("missing source", row[3])
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			meta := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(meta, "objects/Account/Account.object-meta.xml"), "<CustomObject><sharingModel>Private</sharingModel></CustomObject>")
			if model != "default" {
				writeFile(t, filepath.Join(meta, "objects/Contact/Contact.object-meta.xml"), "<CustomObject><sharingModel>"+model+"</sharingModel></CustomObject>")
			}
			if route == "@IsTest" {
				writeFile(t, filepath.Join(meta, "classes/FieldProbe.cls"), "@IsTest private class FieldProbe { @IsTest static void probe() { "+body+" } }")
				writeFile(t, filepath.Join(meta, "classes/FieldProbe.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			var result sema.Result
			switch route {
			case "@IsTest":
				result = sema.Analyze(index)
			case "anonymous":
				result = sema.AnalyzeAnonymous(index, body, api)
			default:
				t.Fatal(route)
			}
			got := "compiled"
			if result.HasErrors() {
				var msgs []string
				for _, diag := range result.Diagnostics {
					if diag.Severity == "error" {
						msg := diag.NativeMessage
						if msg == "" {
							msg = diag.Message
						}
						msgs = append(msgs, msg)
					}
				}
				got = strings.Join(msgs, "\n")
			}
			if got != row[4] {
				t.Fatalf("Glade %q, native %q", got, row[4])
			}
		})
	}
}
