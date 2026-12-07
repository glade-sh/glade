@IsTest(SeeAllData=true)
private class ActionPlanTemplateFixtureTest {
    @IsTest
    static void requiresPublishedTemplate() {
        List<ActionPlanTemplate> rows = [
            SELECT Id FROM ActionPlanTemplate WHERE Name = 'Seeded Test Template'
        ];
        System.assert(!rows.isEmpty(), 'This test requires a seeded template');
        System.assertEquals(1, rows.size(), 'Expected one fixture template');
        Id templateId = rows[0].Id;
        System.assertEquals(1, [
            SELECT COUNT() FROM ActionPlanTemplate WHERE Id = :templateId AND Status = 'Final'
        ], 'Expected the fixture template to be published');

        List<ActionPlanTemplateVersion> versions = [
            SELECT Id FROM ActionPlanTemplateVersion
            WHERE ActionPlanTemplateId = :templateId AND Status = 'Final'
        ];
        System.assertEquals(1, versions.size(), 'Expected one published fixture version');
        Id versionId = versions[0].Id;
        System.assertEquals(1, [
            SELECT COUNT() FROM ActionPlanTemplateItem
            WHERE ActionPlanTemplateVersionId = :versionId AND ItemEntityType = 'Task'
        ], 'Expected one task on the published fixture version');
    }
}
