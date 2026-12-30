@IsTest
private class FoBigTest {
    @IsTest static void none_201_none_partial() { System.assert(false, 'OBS ' + FoRun.big('none', 201, -1, '', false, 'lim')); }
    @IsTest static void none_201_none_atomic() { System.assert(false, 'OBS ' + FoRun.big('none', 201, -1, '', true, 'lim')); }
    @IsTest static void none_201_before100_partial() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 100, 'before', false, 'lim')); }
    @IsTest static void none_201_before100_atomic() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 100, 'before', true, 'lim')); }
    @IsTest static void none_201_after100_partial() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 100, 'after', false, 'lim')); }
    @IsTest static void none_201_after100_atomic() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 100, 'after', true, 'lim')); }
    @IsTest static void none_201_after200_partial() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 200, 'after', false, 'lim')); }
    @IsTest static void none_201_after200_atomic() { System.assert(false, 'OBS ' + FoRun.big('none', 201, 200, 'after', true, 'lim')); }
    @IsTest static void act_201_none_partial() { System.assert(false, 'OBS ' + FoRun.big('act', 201, -1, '', false, 'lim')); }
    @IsTest static void act_201_none_atomic() { System.assert(false, 'OBS ' + FoRun.big('act', 201, -1, '', true, 'lim')); }
    @IsTest static void act_201_before100_partial() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 100, 'before', false, 'lim')); }
    @IsTest static void act_201_before100_atomic() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 100, 'before', true, 'lim')); }
    @IsTest static void act_201_after100_partial() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 100, 'after', false, 'lim')); }
    @IsTest static void act_201_after100_atomic() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 100, 'after', true, 'lim')); }
    @IsTest static void act_201_after200_partial() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 200, 'after', false, 'lim')); }
    @IsTest static void act_201_after200_atomic() { System.assert(false, 'OBS ' + FoRun.big('act', 201, 200, 'after', true, 'lim')); }
    @IsTest static void log_201_none_partial() { System.assert(false, 'OBS ' + FoRun.big('log', 201, -1, '', false, 'lim')); }
    @IsTest static void log_201_none_atomic() { System.assert(false, 'OBS ' + FoRun.big('log', 201, -1, '', true, 'lim')); }
    @IsTest static void log_201_before100_partial() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 100, 'before', false, 'lim')); }
    @IsTest static void log_201_before100_atomic() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 100, 'before', true, 'lim')); }
    @IsTest static void log_201_after100_partial() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 100, 'after', false, 'lim')); }
    @IsTest static void log_201_after100_atomic() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 100, 'after', true, 'lim')); }
    @IsTest static void log_201_after200_partial() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 200, 'after', false, 'lim')); }
    @IsTest static void log_201_after200_atomic() { System.assert(false, 'OBS ' + FoRun.big('log', 201, 200, 'after', true, 'lim')); }
}
