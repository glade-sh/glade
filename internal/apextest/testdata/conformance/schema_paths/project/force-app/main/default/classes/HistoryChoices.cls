public class HistoryChoices {
    public static String read() {
        List<String> choices = new List<String>();
        for (Schema.PicklistEntry entry : TimeSheetEntryHistory.Field.getDescribe().getPicklistValues()) {
            choices.add(entry.getValue());
        }
        return String.join(choices, ',');
    }
}
