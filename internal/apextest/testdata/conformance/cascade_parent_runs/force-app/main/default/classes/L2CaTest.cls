@IsTest
private class L2CaTest {
    @IsTest static void all() { L2Ca.go(new List<String>{'B00', 'M00', 'Y00', 'E00'}); }
    @IsTest static void back() { L2Ca.go(new List<String>{'E00', 'Y00', 'M00', 'B00'}); }
    @IsTest static void split() { L2Ca.go(new List<String>{'B00', 'M01', 'Y10', 'E00', 'B11', 'M10', 'Y01', 'E11'}); }
    @IsTest static void two() { L2Ca.go(new List<String>{'Y00', 'M00', 'M01'}); }
    @IsTest static void mix() { L2Ca.go(new List<String>{'E01', 'B01', 'M11', 'Y00', 'B10', 'E10'}); }
    @IsTest static void about() { L2Ca.about(); }
}
