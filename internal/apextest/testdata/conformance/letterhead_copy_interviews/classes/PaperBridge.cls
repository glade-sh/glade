@IsTest
public class PaperBridge {
    public static String forward(List<SObject> items) {
        return PaperWriter.saveRows(items);
    }
    public static SObject build(String kind) {
        SObject item = Schema.getGlobalDescribe().get(kind).newSObject(null, true);
        item.put('Name', 'Start');
        item.clear();
        item.put('Name', 'Replacement');
        return item.clone(false, true, false, false);
    }
}
