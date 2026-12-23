@IsTest
private class ItsSharingOrderTest {
    public class Mid { without sharing with sharing class DeepR {} with sharing /* c */ without sharing class DeepC {} private class Deeper { without sharing with sharing class DeepR3 {} } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
