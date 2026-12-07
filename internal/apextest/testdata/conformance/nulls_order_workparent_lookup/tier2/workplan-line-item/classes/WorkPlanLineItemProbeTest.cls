@IsTest private class WorkPlanLineItemProbeTest {
    @IsTest static void probe() {
        System.assert(false, 'OBS|' + WorkPlanLineItemProbe.observe());
    }
}
