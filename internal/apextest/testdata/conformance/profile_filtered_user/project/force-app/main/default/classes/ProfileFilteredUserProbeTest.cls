@IsTest
private class ProfileFilteredUserProbeTest {
    @IsTest static void observe() {
        System.assert(false, 'OBS|' + JSON.serialize(ProfileFilteredUserProbe.observe()));
    }
}
