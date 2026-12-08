@IsTest
private class ElementProbeTest {
    @IsTest static void pe07Stop() {
        ElementProbe.observe('PE07', 'order', 'stop');
    }

    @IsTest static void pe07Deliver() {
        ElementProbe.observe('PE07', 'order', 'deliver');
    }

    @IsTest static void filteredStop() {
        ElementProbe.observe('filtered', 'reject', 'stop');
    }
}
