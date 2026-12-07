@IsTest
private class ReportLinkProbe62 {
    private static String reportLink(String origin, String leaf) {
        return origin + leaf;
    }

    @IsTest static void compareOrigins() {
        String leaf = '/probe-report';
        String contextOrigin = URL.getOrgDomainUrl().toExternalForm();
        System.assert(contextOrigin.startsWith('https://'));
        for (String origin : new List<String>{contextOrigin, 'https://reports.example.invalid', ''}) {
            String link = reportLink(origin, leaf);
            Boolean absoluteHttps = link.startsWith('https://');
            System.assertNotEquals(null, link);
            System.assertEquals(origin == '' ? leaf : origin + leaf, link);
            System.assertEquals(origin != '', absoluteHttps);
            String label = origin == '' ? 'blank' : (origin == contextOrigin ? 'context' : 'reserved');
            System.debug('REPORT_PROBE|' + label + '|leaf=' + link.endsWith(leaf) + '|matchesOrigin=' + (link == origin + leaf) + '|absoluteHttps=' + absoluteHttps);
        }
    }
}
