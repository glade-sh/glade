@IsTest private class FvTaP30 {
    @IsTest static void t_field_N() { FvKit.go('a', 'field_N', 'val', false); }
    @IsTest static void t_none_N() { FvKit.go('a', 'none_N', 'val', false); }
    @IsTest static void t_field_Cur() { FvKit.go('a', 'field_Cur', 'val', false); }
    @IsTest static void t_none_Cur() { FvKit.go('a', 'none_Cur', 'val', false); }
    @IsTest static void t_field_Day() { FvKit.go('a', 'field_Day', 'val', false); }
    @IsTest static void t_none_Day() { FvKit.go('a', 'none_Day', 'val', false); }
    @IsTest static void t_field_At() { FvKit.go('a', 'field_At', 'val', false); }
    @IsTest static void t_none_At() { FvKit.go('a', 'none_At', 'val', false); }
    @IsTest static void t_field_Box() { FvKit.go('a', 'field_Box', 'val', true); }
    @IsTest static void t_none_Box() { FvKit.go('a', 'none_Box', 'val', true); }
    @IsTest static void t_field_Pick() { FvKit.go('a', 'field_Pick', 'val', false); }
    @IsTest static void t_none_Pick() { FvKit.go('a', 'none_Pick', 'val', false); }
    @IsTest static void t_field_T() { FvKit.go('a', 'field_T', 'val', false); }
    @IsTest static void t_none_T() { FvKit.go('a', 'none_T', 'val', false); }
    @IsTest static void t_textToPick() { FvKit.go('a', 'textToPick', 'val', false); }
    @IsTest static void t_at_toDay() { FvKit.go('a', 'at_toDay', 'val', false); }
    @IsTest static void t_day_toAt() { FvKit.go('a', 'day_toAt', 'val', false); }
    @IsTest static void t_pick_pickVarToText() { FvKit.go('a', 'pick_pickVarToText', 'val', false); }
}
