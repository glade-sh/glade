public class EventMap {
    public static Boolean present() {
        return Schema.getGlobalDescribe().get('TimeSheetEntryChangeEvent').getDescribe().fields.getMap().containsKey('ReferenceRecordId');
    }
}
