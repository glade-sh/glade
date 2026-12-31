@IsTest
private class FoPlainTest {
    @IsTest static void Account_none_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,-,-', false, null)); }
    @IsTest static void Account_none_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,-,-', true, null)); }
    @IsTest static void Account_none_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,before,-', false, null)); }
    @IsTest static void Account_none_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,before,-', true, null)); }
    @IsTest static void Account_none_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,after,-', false, null)); }
    @IsTest static void Account_none_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,after,-', true, null)); }
    @IsTest static void Account_none_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,flow,-', false, null)); }
    @IsTest static void Account_none_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'none', '-,flow,-', true, null)); }
    @IsTest static void Account_act_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,-,-', false, null)); }
    @IsTest static void Account_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,-,-', true, null)); }
    @IsTest static void Account_act_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,before,-', false, null)); }
    @IsTest static void Account_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,before,-', true, null)); }
    @IsTest static void Account_act_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,after,-', false, null)); }
    @IsTest static void Account_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,after,-', true, null)); }
    @IsTest static void Account_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,flow,-', false, null)); }
    @IsTest static void Account_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'act', '-,flow,-', true, null)); }
    @IsTest static void Account_log_refused_partial() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'log', '-,-,-', false, 'Yurt')); }
    @IsTest static void Account_log_refused_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Account', 'log', '-,-,-', true, 'Yurt')); }
    @IsTest static void Account_merge_log_refused_1_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Account', '-', 'statement', 'Xeno')); }
    @IsTest static void Account_merge_log_refused_1_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Account', '-', 'partial', 'Xeno')); }
    @IsTest static void Account_merge_log_refused_2_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Account', '-,-', 'statement', 'Xeno')); }
    @IsTest static void Account_merge_log_refused_2_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Account', '-,-', 'partial', 'Xeno')); }
    @IsTest static void Contact_none_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,-,-', false, null)); }
    @IsTest static void Contact_none_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,-,-', true, null)); }
    @IsTest static void Contact_none_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,before,-', false, null)); }
    @IsTest static void Contact_none_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,before,-', true, null)); }
    @IsTest static void Contact_none_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,after,-', false, null)); }
    @IsTest static void Contact_none_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,after,-', true, null)); }
    @IsTest static void Contact_none_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,flow,-', false, null)); }
    @IsTest static void Contact_none_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'none', '-,flow,-', true, null)); }
    @IsTest static void Contact_act_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,-,-', false, null)); }
    @IsTest static void Contact_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,-,-', true, null)); }
    @IsTest static void Contact_act_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,before,-', false, null)); }
    @IsTest static void Contact_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,before,-', true, null)); }
    @IsTest static void Contact_act_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,after,-', false, null)); }
    @IsTest static void Contact_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,after,-', true, null)); }
    @IsTest static void Contact_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,flow,-', false, null)); }
    @IsTest static void Contact_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'act', '-,flow,-', true, null)); }
    @IsTest static void Contact_log_refused_partial() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'log', '-,-,-', false, 'Yurt')); }
    @IsTest static void Contact_log_refused_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Contact', 'log', '-,-,-', true, 'Yurt')); }
    @IsTest static void Contact_merge_log_refused_1_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Contact', '-', 'statement', 'Xeno')); }
    @IsTest static void Contact_merge_log_refused_1_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Contact', '-', 'partial', 'Xeno')); }
    @IsTest static void Contact_merge_log_refused_2_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Contact', '-,-', 'statement', 'Xeno')); }
    @IsTest static void Contact_merge_log_refused_2_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Contact', '-,-', 'partial', 'Xeno')); }
    @IsTest static void Lead_none_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,-,-', false, null)); }
    @IsTest static void Lead_none_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,-,-', true, null)); }
    @IsTest static void Lead_none_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,before,-', false, null)); }
    @IsTest static void Lead_none_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,before,-', true, null)); }
    @IsTest static void Lead_none_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,after,-', false, null)); }
    @IsTest static void Lead_none_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,after,-', true, null)); }
    @IsTest static void Lead_none_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,flow,-', false, null)); }
    @IsTest static void Lead_none_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'none', '-,flow,-', true, null)); }
    @IsTest static void Lead_act_none_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,-,-', false, null)); }
    @IsTest static void Lead_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,-,-', true, null)); }
    @IsTest static void Lead_act_before_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,before,-', false, null)); }
    @IsTest static void Lead_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,before,-', true, null)); }
    @IsTest static void Lead_act_after_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,after,-', false, null)); }
    @IsTest static void Lead_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,after,-', true, null)); }
    @IsTest static void Lead_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,flow,-', false, null)); }
    @IsTest static void Lead_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'act', '-,flow,-', true, null)); }
    @IsTest static void Lead_log_refused_partial() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'log', '-,-,-', false, 'Yurt')); }
    @IsTest static void Lead_log_refused_atomic() { System.assert(false, 'OBS ' + FoRun.plain('Lead', 'log', '-,-,-', true, 'Yurt')); }
    @IsTest static void Lead_merge_log_refused_1_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Lead', '-', 'statement', 'Xeno')); }
    @IsTest static void Lead_merge_log_refused_1_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Lead', '-', 'partial', 'Xeno')); }
    @IsTest static void Lead_merge_log_refused_2_statement() { System.assert(false, 'OBS ' + FoRun.fuseLog('Lead', '-,-', 'statement', 'Xeno')); }
    @IsTest static void Lead_merge_log_refused_2_partial() { System.assert(false, 'OBS ' + FoRun.fuseLog('Lead', '-,-', 'partial', 'Xeno')); }
}
