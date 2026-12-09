@IsTest private class G2ReceiverObjectFirstTest {
    @IsTest static void probe() {
        Object lastDate = Date.today();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
