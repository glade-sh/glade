@IsTest
private class DepthInnerProbeTest {
    @IsTest
    static void n90() {
        System.assertEquals(90, new DepthOuter.Level().down(90));
    }
    @IsTest
    static void n100() {
        System.assertEquals(100, new DepthOuter.Level().down(100));
    }
    @IsTest
    static void n150() {
        System.assertEquals(150, new DepthOuter.Level().down(150));
    }
    @IsTest
    static void n200() {
        System.assertEquals(200, new DepthOuter.Level().down(200));
    }
    @IsTest
    static void n500() {
        System.assertEquals(500, new DepthOuter.Level().down(500));
    }
    @IsTest
    static void n990() {
        System.assertEquals(990, new DepthOuter.Level().down(990));
    }
    @IsTest
    static void n995() {
        System.assertEquals(995, new DepthOuter.Level().down(995));
    }
    @IsTest
    static void n996() {
        System.assertEquals(996, new DepthOuter.Level().down(996));
    }
    @IsTest
    static void n997() {
        System.assertEquals(997, new DepthOuter.Level().down(997));
    }
    @IsTest
    static void n998() {
        System.assertEquals(998, new DepthOuter.Level().down(998));
    }
    @IsTest
    static void n999() {
        System.assertEquals(999, new DepthOuter.Level().down(999));
    }
    @IsTest
    static void n1000() {
        System.assertEquals(1000, new DepthOuter.Level().down(1000));
    }
    @IsTest
    static void n1001() {
        System.assertEquals(1001, new DepthOuter.Level().down(1001));
    }
    @IsTest
    static void n1002() {
        System.assertEquals(1002, new DepthOuter.Level().down(1002));
    }
    @IsTest
    static void n1003() {
        System.assertEquals(1003, new DepthOuter.Level().down(1003));
    }
}
