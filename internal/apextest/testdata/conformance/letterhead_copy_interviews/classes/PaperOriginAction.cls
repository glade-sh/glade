public class PaperOriginAction {
    public static SObject prepared;
    @InvocableMethod(label='Copy a sheet')
    public static void copySheet() {
        List<SObject> copies = new List<SObject>{ prepared }.deepClone(false, false, false);
    }
}
