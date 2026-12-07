@IsTest
private class G3NettleProbeTest {
    @IsTest
    static void capture() {
        String firstOutcome = 'accepted';
        try {
            Id first = 'a!b@c#d$e%f^g&h';
        } catch (Exception failure) {
            firstOutcome = failure.getTypeName();
        }

        String secondOutcome = 'accepted';
        try {
            Id second = '9?8/7+6=5_4-3.2';
        } catch (Exception failure) {
            secondOutcome = failure.getTypeName();
        }

        String result = 'first=' + firstOutcome + ',second=' + secondOutcome;
        System.assert(false, 'G3OUT=' + result);
    }
}
