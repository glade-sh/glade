@IsTest private class HvTest {
    @IsTest static void direct_true() { HvKit.direct('true'); }
    @IsTest static void direct_false() { HvKit.direct('false'); }
    @IsTest static void direct_falseNoDefault() { HvKit.direct('falseNoDefault'); }
    @IsTest static void direct_trueNoDefault() { HvKit.direct('trueNoDefault'); }
    @IsTest static void direct_two() { HvKit.direct('two'); }
    @IsTest static void direct_bothFalse() { HvKit.direct('bothFalse'); }
    @IsTest static void direct_noCondition() { HvKit.direct('noCondition'); }
}
