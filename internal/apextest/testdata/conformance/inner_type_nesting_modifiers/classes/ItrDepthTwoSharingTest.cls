@IsTest
private class ItrDepthTwoSharingTest {
    public class Mid { public with sharing without sharing class DeepW {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
