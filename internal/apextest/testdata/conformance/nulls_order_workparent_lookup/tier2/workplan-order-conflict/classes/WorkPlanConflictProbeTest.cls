@IsTest private class WorkPlanConflictProbeTest {
    @IsTest static void probe() {
        System.assert(false, 'OBS|' + WorkPlanConflictProbe.observe());
    }
}
