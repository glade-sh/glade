public class EntryFields {
    public static Boolean present() {
        return Schema.SObjectType.TimeSheetEntryChangeEvent.fields.getMap().containsKey('ReferenceRecordId');
    }
}
