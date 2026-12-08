@IsTest private class G2ReceiverDateTimeStandaloneTest {
    @IsTest static void probe() {
        Datetime lastDate = Datetime.now();
        Long result = lastDate.addDays(2).getTime();
    }
}
