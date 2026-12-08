@IsTest
private class DocumentTemplateTest {
    @IsTest(SeeAllData=true)
    static void readsDeployedTemplate() {
        List<Document> rows = [SELECT Body FROM Document WHERE Name = 'Probe Document'];
        System.assertEquals(1, rows.size(), 'A deployed Document fixture is required');
        System.assertEquals('Probe template body.\n', rows[0].Body.toString());
    }
}
