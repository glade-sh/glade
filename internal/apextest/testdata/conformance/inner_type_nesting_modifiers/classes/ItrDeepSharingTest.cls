@IsTest
private class ItrDeepSharingTest {
    public class Mid { private class Deeper { with sharing without sharing class DeepW {} } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
