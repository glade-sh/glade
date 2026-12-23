public class CtsSchedule implements Schedulable {
    public void execute(SchedulableContext context) { CtsHelper.lastValue = CtsHelper.obs(); }
}
