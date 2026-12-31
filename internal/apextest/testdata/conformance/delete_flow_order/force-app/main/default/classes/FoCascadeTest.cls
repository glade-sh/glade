@IsTest
private class FoCascadeTest {
    @IsTest static void none_act_none_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,-,-', false, 'look')); }
    @IsTest static void none_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,-,-', true, 'look')); }
    @IsTest static void none_act_kidBefore_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,before,-', false, 'look')); }
    @IsTest static void none_act_kidBefore_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,before,-', true, 'look')); }
    @IsTest static void none_act_kidAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,after,-', false, 'look')); }
    @IsTest static void none_act_kidAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,after,-', true, 'look')); }
    @IsTest static void none_act_kidFlow_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,flow,-', false, 'look')); }
    @IsTest static void none_act_kidFlow_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,-,-', '-,flow,-', true, 'look')); }
    @IsTest static void none_act_parentAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,after,-', '-,-,-', false, 'look')); }
    @IsTest static void none_act_parentAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'act', '-,after,-', '-,-,-', true, 'look')); }
    @IsTest static void none_log_none_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,-,-', false, 'look')); }
    @IsTest static void none_log_none_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,-,-', true, 'look')); }
    @IsTest static void none_log_kidBefore_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,before,-', false, 'look')); }
    @IsTest static void none_log_kidBefore_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,before,-', true, 'look')); }
    @IsTest static void none_log_kidAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,after,-', false, 'look')); }
    @IsTest static void none_log_kidAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,after,-', true, 'look')); }
    @IsTest static void none_log_kidFlow_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,flow,-', false, 'look')); }
    @IsTest static void none_log_kidFlow_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,-,-', '-,flow,-', true, 'look')); }
    @IsTest static void none_log_parentAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,after,-', '-,-,-', false, 'look')); }
    @IsTest static void none_log_parentAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('none', 'log', '-,after,-', '-,-,-', true, 'look')); }
    @IsTest static void act_act_none_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,-,-', false, 'look')); }
    @IsTest static void act_act_none_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,-,-', true, 'look')); }
    @IsTest static void act_act_kidBefore_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,before,-', false, 'look')); }
    @IsTest static void act_act_kidBefore_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,before,-', true, 'look')); }
    @IsTest static void act_act_kidAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,after,-', false, 'look')); }
    @IsTest static void act_act_kidAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,after,-', true, 'look')); }
    @IsTest static void act_act_kidFlow_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,flow,-', false, 'look')); }
    @IsTest static void act_act_kidFlow_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,-,-', '-,flow,-', true, 'look')); }
    @IsTest static void act_act_parentAfter_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,after,-', '-,-,-', false, 'look')); }
    @IsTest static void act_act_parentAfter_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', 'act', '-,after,-', '-,-,-', true, 'look')); }
}
