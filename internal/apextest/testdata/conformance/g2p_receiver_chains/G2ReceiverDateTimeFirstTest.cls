@IsTest private class G2ReceiverDateTimeFirstTest {
    @IsTest static void probe() {
        Datetime lastDate = Datetime.now();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
