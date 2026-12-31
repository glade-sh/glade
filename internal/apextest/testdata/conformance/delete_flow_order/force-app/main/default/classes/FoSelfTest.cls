@IsTest
private class FoSelfTest {
    @IsTest static void selfRef_none_partial() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,-,-', false, '')); }
    @IsTest static void selfRef_none_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,-,-', true, '')); }
    @IsTest static void selfRef_before_partial() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,before,-', false, '')); }
    @IsTest static void selfRef_before_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,before,-', true, '')); }
    @IsTest static void selfRef_after_partial() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,after,-', false, '')); }
    @IsTest static void selfRef_after_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,after,-', true, '')); }
    @IsTest static void selfRef_upd_partial() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,upd,-', false, '')); }
    @IsTest static void selfRef_upd_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfRef', '-,upd,-', true, '')); }
    @IsTest static void selfFlt_none_partial() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,-,-', false, '')); }
    @IsTest static void selfFlt_none_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,-,-', true, '')); }
    @IsTest static void selfFlt_before_partial() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,before,-', false, '')); }
    @IsTest static void selfFlt_before_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,before,-', true, '')); }
    @IsTest static void selfFlt_after_partial() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,after,-', false, '')); }
    @IsTest static void selfFlt_after_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,after,-', true, '')); }
    @IsTest static void selfFlt_upd_partial() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,upd,-', false, '')); }
    @IsTest static void selfFlt_upd_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfFlt', '-,upd,-', true, '')); }
    @IsTest static void selfAsg_none_partial() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,-,-', false, '')); }
    @IsTest static void selfAsg_none_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,-,-', true, '')); }
    @IsTest static void selfAsg_before_partial() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,before,-', false, '')); }
    @IsTest static void selfAsg_before_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,before,-', true, '')); }
    @IsTest static void selfAsg_after_partial() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,after,-', false, '')); }
    @IsTest static void selfAsg_after_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,after,-', true, '')); }
    @IsTest static void selfAsg_upd_partial() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,upd,-', false, '')); }
    @IsTest static void selfAsg_upd_atomic() { System.assert(false, 'OBS ' + FoRun.src('selfAsg', '-,upd,-', true, '')); }
}
