@IsTest
private class ArtifactConsumerTest {
    @IsTest
    static void resolvesArtifactDependencyTypeShape() {
        vendnsc.DependencyService service;
        System.assertEquals(true, service == null);
    }
}
