@IsTest private class NestedDtoProbeTest {
    @IsTest static void observe() {
        System.assert(false, 'OBS|'+JSON.serialize(NestedDtoProbe.observations()));
    }
}
