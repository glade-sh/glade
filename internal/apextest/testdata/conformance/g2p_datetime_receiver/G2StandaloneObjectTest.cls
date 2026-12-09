@IsTest private class G2StandaloneObjectTest {
    @IsTest static void probe() {
        Object lastDate = Date.today();
        Long result = lastDate.addDays(2).getTime();
    }
}
