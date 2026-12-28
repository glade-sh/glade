public class JobLookup {
    static String read(Map<Id, String> items, String key) {
        List<String> out = new List<String>();
        try { out.add('has=' + items.containsKey(key)); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
        try { out.add('get=' + items.get(key)); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
        try { out.add('remove=' + items.remove(key)); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
        return String.join(out, ',');
    }
    public static String report() {
        Map<Id, String> items = new Map<Id, String>();
        List<String> out = new List<String>();
        String zero = '000000000000000';
        out.add('empty: ' + read(items, zero));
        items.put(zero + '000', 'valid');
        out.add('zero: ' + read(items, zero));
        out.add('short: ' + read(items, 'short'));
        out.add('prefix: ' + read(items, 'ABC000000000001'));
        out.add('null: ' + read(items, null));
        out.add('blank: ' + read(items, ''));
        out.add('valid: ' + read(items, zero + '000'));
        items.put(null, 'nil');
        out.add('nil: ' + read(items, null));
        Map<String,String> text = new Map<String,String>{zero => 'plain'};
        out.add('text: ' + text.containsKey(zero) + ',' + text.get(zero));
        return String.join(out, '\n');
    }
}
