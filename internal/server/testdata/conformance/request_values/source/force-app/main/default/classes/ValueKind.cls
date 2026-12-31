public class ValueKind {
    public static String of(SObject r) {
        List<String> parts = new List<String>();
        for (String f : new List<String>{ 'Num__c', 'UNum__c', 'Whole__c', 'Cur__c', 'Pct__c', 'Txt__c', 'Box__c', 'Day__c', 'At__c', 'Clock__c' }) {
            Object v = r.get(f);
            String kind = v == null ? 'null' : v instanceof Integer ? 'Integer' : v instanceof Decimal ? 'Decimal' : v instanceof Boolean ? 'Boolean'
                : v instanceof Datetime ? 'Datetime' : v instanceof Date ? 'Date' : v instanceof Time ? 'Time' : v instanceof String ? 'String' : 'other';
            String text = v == null ? '' : v instanceof Datetime ? String.valueOf(((Datetime) v).getTime()) : String.valueOf(v);
            parts.add(f + '=' + kind + ':' + text);
        }
        return String.join(parts, ',');
    }
}
