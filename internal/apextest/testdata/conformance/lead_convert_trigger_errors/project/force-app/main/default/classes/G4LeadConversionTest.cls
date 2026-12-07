@IsTest
private class G4LeadConversionTest {
    @IsTest static void observe() {
        System.assert(false, 'OBS|' + JSON.serialize(G4LeadConversionObservation.observe()));
    }
}
