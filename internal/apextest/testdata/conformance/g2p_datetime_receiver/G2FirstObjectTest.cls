@IsTest private class G2FirstObjectTest {
    @IsTest static void probe() {
        Object lastDate = Date.today();
        Datetime result = Datetime.newInstance(lastDate.addDays(2).getTime());
    }
}
