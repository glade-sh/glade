public class HistoryDetail {
    public static String read() {
        List<String> choices = new List<String>();
        for (Schema.PicklistEntry entry : AccountHistory.Field.getDescribe().getPicklistValues()) {
            choices.add(entry.getValue() + '/' + entry.getLabel() + '/' +
                (entry.isActive() ? '1' : '0') + (entry.isDefaultValue() ? '1' : '0'));
        }
        return String.join(choices, ',');
    }
}
