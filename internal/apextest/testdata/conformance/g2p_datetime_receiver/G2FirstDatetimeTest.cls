@IsTest private class G2FirstDatetimeTest {
    @IsTest static void probe() {
        Datetime lastDate = Datetime.newInstance(0L);
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
