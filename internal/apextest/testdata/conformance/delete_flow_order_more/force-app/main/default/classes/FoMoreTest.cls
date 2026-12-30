@IsTest
private class FoMoreTest {
    @IsTest static void chain_none_b6() { System.assert(false, 'OBS ' + FoRun.src('none', 'b1,b2,b3,b4,b5,b6,-', false, 'lim')); }
    @IsTest static void chain_none_a6() { System.assert(false, 'OBS ' + FoRun.src('none', 'a1,a2,a3,a4,a5,a6,-', false, 'lim')); }
    @IsTest static void chain_none_b3() { System.assert(false, 'OBS ' + FoRun.src('none', 'b1,b2,b3,-', false, 'lim')); }
    @IsTest static void chain_none_a3() { System.assert(false, 'OBS ' + FoRun.src('none', 'a1,a2,a3,-', false, 'lim')); }
    @IsTest static void chain_none_b2() { System.assert(false, 'OBS ' + FoRun.src('none', 'b1,b2,-', false, 'lim')); }
    @IsTest static void chain_none_a2() { System.assert(false, 'OBS ' + FoRun.src('none', 'a1,a2,-', false, 'lim')); }
    @IsTest static void chain_act_b6() { System.assert(false, 'OBS ' + FoRun.src('act', 'b1,b2,b3,b4,b5,b6,-', false, 'lim')); }
    @IsTest static void chain_act_a6() { System.assert(false, 'OBS ' + FoRun.src('act', 'a1,a2,a3,a4,a5,a6,-', false, 'lim')); }
    @IsTest static void chain_act_b3() { System.assert(false, 'OBS ' + FoRun.src('act', 'b1,b2,b3,-', false, 'lim')); }
    @IsTest static void chain_act_a3() { System.assert(false, 'OBS ' + FoRun.src('act', 'a1,a2,a3,-', false, 'lim')); }
    @IsTest static void chain_act_b2() { System.assert(false, 'OBS ' + FoRun.src('act', 'b1,b2,-', false, 'lim')); }
    @IsTest static void chain_act_a2() { System.assert(false, 'OBS ' + FoRun.src('act', 'a1,a2,-', false, 'lim')); }
    @IsTest static void chain_log_b6() { System.assert(false, 'OBS ' + FoRun.src('log', 'b1,b2,b3,b4,b5,b6,-', false, 'lim')); }
    @IsTest static void chain_log_a6() { System.assert(false, 'OBS ' + FoRun.src('log', 'a1,a2,a3,a4,a5,a6,-', false, 'lim')); }
    @IsTest static void chain_log_b3() { System.assert(false, 'OBS ' + FoRun.src('log', 'b1,b2,b3,-', false, 'lim')); }
    @IsTest static void chain_log_a3() { System.assert(false, 'OBS ' + FoRun.src('log', 'a1,a2,a3,-', false, 'lim')); }
    @IsTest static void chain_log_b2() { System.assert(false, 'OBS ' + FoRun.src('log', 'b1,b2,-', false, 'lim')); }
    @IsTest static void chain_log_a2() { System.assert(false, 'OBS ' + FoRun.src('log', 'a1,a2,-', false, 'lim')); }
    @IsTest static void sum_all_none_partial() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,-,-', false)); }
    @IsTest static void sum_all_none_atomic() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,-,-', true)); }
    @IsTest static void sum_all_before_partial() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,before,-', false)); }
    @IsTest static void sum_all_before_atomic() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,before,-', true)); }
    @IsTest static void sum_all_after_partial() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,after,-', false)); }
    @IsTest static void sum_all_after_atomic() { System.assert(false, 'OBS ' + FoRun.sum('all', '-,after,-', true)); }
    @IsTest static void sum_self_none_partial() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,-,-', false)); }
    @IsTest static void sum_self_none_atomic() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,-,-', true)); }
    @IsTest static void sum_self_before_partial() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,before,-', false)); }
    @IsTest static void sum_self_before_atomic() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,before,-', true)); }
    @IsTest static void sum_self_after_partial() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,after,-', false)); }
    @IsTest static void sum_self_after_atomic() { System.assert(false, 'OBS ' + FoRun.sum('self', '-,after,-', true)); }
    @IsTest static void sum_sib_none_partial() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,-,-', false)); }
    @IsTest static void sum_sib_none_atomic() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,-,-', true)); }
    @IsTest static void sum_sib_before_partial() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,before,-', false)); }
    @IsTest static void sum_sib_before_atomic() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,before,-', true)); }
    @IsTest static void sum_sib_after_partial() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,after,-', false)); }
    @IsTest static void sum_sib_after_atomic() { System.assert(false, 'OBS ' + FoRun.sum('sib', '-,after,-', true)); }
    @IsTest static void Lkc_act_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,-,-', false)); }
    @IsTest static void Lkc_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,-,-', true)); }
    @IsTest static void Lkc_act_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,before,-', false)); }
    @IsTest static void Lkc_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,before,-', true)); }
    @IsTest static void Lkc_act_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,after,-', false)); }
    @IsTest static void Lkc_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,after,-', true)); }
    @IsTest static void Lkc_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,flow,-', false)); }
    @IsTest static void Lkc_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'act', '-,flow,-', true)); }
    @IsTest static void Lkc_log_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,-,-', false)); }
    @IsTest static void Lkc_log_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,-,-', true)); }
    @IsTest static void Lkc_log_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,before,-', false)); }
    @IsTest static void Lkc_log_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,before,-', true)); }
    @IsTest static void Lkc_log_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,after,-', false)); }
    @IsTest static void Lkc_log_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,after,-', true)); }
    @IsTest static void Lkc_log_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,flow,-', false)); }
    @IsTest static void Lkc_log_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkc__c', 'log', '-,flow,-', true)); }
    @IsTest static void Lkn_act_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,-,-', false)); }
    @IsTest static void Lkn_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,-,-', true)); }
    @IsTest static void Lkn_act_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,before,-', false)); }
    @IsTest static void Lkn_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,before,-', true)); }
    @IsTest static void Lkn_act_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,after,-', false)); }
    @IsTest static void Lkn_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,after,-', true)); }
    @IsTest static void Lkn_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,flow,-', false)); }
    @IsTest static void Lkn_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'act', '-,flow,-', true)); }
    @IsTest static void Lkn_log_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,-,-', false)); }
    @IsTest static void Lkn_log_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,-,-', true)); }
    @IsTest static void Lkn_log_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,before,-', false)); }
    @IsTest static void Lkn_log_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,before,-', true)); }
    @IsTest static void Lkn_log_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,after,-', false)); }
    @IsTest static void Lkn_log_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,after,-', true)); }
    @IsTest static void Lkn_log_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,flow,-', false)); }
    @IsTest static void Lkn_log_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoLkn__c', 'log', '-,flow,-', true)); }
    @IsTest static void Gra_act_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,-,-', false)); }
    @IsTest static void Gra_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,-,-', true)); }
    @IsTest static void Gra_act_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,before,-', false)); }
    @IsTest static void Gra_act_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,before,-', true)); }
    @IsTest static void Gra_act_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,after,-', false)); }
    @IsTest static void Gra_act_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,after,-', true)); }
    @IsTest static void Gra_act_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,flow,-', false)); }
    @IsTest static void Gra_act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'act', '-,flow,-', true)); }
    @IsTest static void Gra_log_none_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,-,-', false)); }
    @IsTest static void Gra_log_none_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,-,-', true)); }
    @IsTest static void Gra_log_before_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,before,-', false)); }
    @IsTest static void Gra_log_before_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,before,-', true)); }
    @IsTest static void Gra_log_after_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,after,-', false)); }
    @IsTest static void Gra_log_after_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,after,-', true)); }
    @IsTest static void Gra_log_flow_partial() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,flow,-', false)); }
    @IsTest static void Gra_log_flow_atomic() { System.assert(false, 'OBS ' + FoRun.lookups('FoGra__c', 'log', '-,flow,-', true)); }
}
