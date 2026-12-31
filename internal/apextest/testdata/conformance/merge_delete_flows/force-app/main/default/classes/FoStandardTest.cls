@IsTest
private class FoStandardTest {
    @IsTest static void act_none_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,-,-', false)); }
    @IsTest static void act_none_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,-,-', true)); }
    @IsTest static void act_before_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,before,-', false)); }
    @IsTest static void act_before_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,before,-', true)); }
    @IsTest static void act_after_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,after,-', false)); }
    @IsTest static void act_after_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,after,-', true)); }
    @IsTest static void act_flow_partial() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,flow,-', false)); }
    @IsTest static void act_flow_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('act', '-,flow,-', true)); }
    @IsTest static void log_none_partial() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,-,-', false)); }
    @IsTest static void log_none_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,-,-', true)); }
    @IsTest static void log_before_partial() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,before,-', false)); }
    @IsTest static void log_before_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,before,-', true)); }
    @IsTest static void log_after_partial() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,after,-', false)); }
    @IsTest static void log_after_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,after,-', true)); }
    @IsTest static void log_flow_partial() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,flow,-', false)); }
    @IsTest static void log_flow_atomic() { System.assert(false, 'OBS ' + FoRun.cascade('log', '-,flow,-', true)); }
}
