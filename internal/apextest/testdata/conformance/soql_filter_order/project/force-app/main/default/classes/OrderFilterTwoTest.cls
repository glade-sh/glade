@IsTest
private class OrderFilterTwoTest {
    @TestSetup
    static void seed() {
        OrderFilterSeed.insertRows(new List<Integer>{4,10,1,12,7,3,9,5,13,6,0,11,2,8});
    }
    @IsTest static void all0() { OrderFilterRead.capture(0, ''); }
    @IsTest static void all1() { OrderFilterRead.capture(1, ''); }
    @IsTest static void all2() { OrderFilterRead.capture(2, ''); }
    @IsTest static void all3() { OrderFilterRead.capture(3, ''); }
    @IsTest static void all4() { OrderFilterRead.capture(4, ''); }
    @IsTest static void all5() { OrderFilterRead.capture(5, ''); }
    @IsTest static void all6() { OrderFilterRead.capture(6, ''); }
    @IsTest static void five0() { OrderFilterRead.capture(0, ' LIMIT 5'); }
    @IsTest static void five1() { OrderFilterRead.capture(1, ' LIMIT 5'); }
    @IsTest static void five2() { OrderFilterRead.capture(2, ' LIMIT 5'); }
    @IsTest static void five3() { OrderFilterRead.capture(3, ' LIMIT 5'); }
    @IsTest static void five4() { OrderFilterRead.capture(4, ' LIMIT 5'); }
    @IsTest static void five5() { OrderFilterRead.capture(5, ' LIMIT 5'); }
    @IsTest static void five6() { OrderFilterRead.capture(6, ' LIMIT 5'); }
    @IsTest static void all7() { OrderFilterRead.capture(7, ''); }
    @IsTest static void five7() { OrderFilterRead.capture(7, ' LIMIT 5'); }
    @IsTest static void all8() { OrderFilterRead.capture(8, ''); }
    @IsTest static void five8() { OrderFilterRead.capture(8, ' LIMIT 5'); }
}
