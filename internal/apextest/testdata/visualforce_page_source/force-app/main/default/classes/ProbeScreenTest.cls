@IsTest
private class ProbeScreenTest {
    @IsTest
    static void namedPage() {
        PageReference target = Page.ProbeScreen;
        target.getParameters().put('source', 'probe');
        System.assertEquals('probe', target.getParameters().get('source'));
    }

    @IsTest
    static void constructedPage() {
        PageReference target = new PageReference('/apex/ProbeScreen');
        target.getParameters().put('source', 'probe');
        System.assertEquals('probe', target.getParameters().get('source'));
    }
}
