@IsTest
private class LpTest {
    @IsTest static void user_x() { System.assert(false, 'OBS ' + LpRun.user()); }
    @IsTest static void groups_x() { System.assert(false, 'OBS ' + LpRun.groups()); }
    @IsTest static void own_x() { System.assert(false, 'OBS ' + LpRun.own()); }
    @IsTest static void parent_x() { System.assert(false, 'OBS ' + LpRun.parent()); }
    @IsTest static void label_x() { System.assert(false, 'OBS ' + LpRun.label()); }
    @IsTest static void multi_x() { System.assert(false, 'OBS ' + LpRun.multi()); }
    @IsTest static void standard_x() { System.assert(false, 'OBS ' + LpRun.standard()); }
    @IsTest static void entries_x() { System.assert(false, 'OBS ' + LpRun.entries()); }
    @IsTest static void search_fixed() { System.assert(false, 'OBS ' + LpRun.search(true)); }
    @IsTest static void search_none() { System.assert(false, 'OBS ' + LpRun.search(false)); }
}
