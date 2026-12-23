@IsTest
public without sharing class VersionBridge {
    public static void forward() {
        RequestWriter.assignParent();
    }
}
