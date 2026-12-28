public class ChangeParcel {
    public class Request {
        @InvocableVariable public ParcelItem item;
        @InvocableVariable public ParcelBox box;
        @InvocableVariable public List<ParcelItem> items;
    }
    public static String trace = '';
    @InvocableMethod public static void change(List<Request> requests) {
        Request r = requests[0];
        if (r.item != null) r.item.label = 'edited';
        if (r.box != null) r.box.child.label = 'nested';
        if (r.items != null) r.items[0].label = 'list';
        trace = r.item.label + '/' + r.box.child.label + '/' + r.items[0].label;
    }
}
