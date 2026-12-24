public class L2PrLog {
    public static List<String> events = new List<String>();
    public static Boolean off = true;
    static String at() { return Trigger.isBefore ? 'B' : 'A'; }
    // Every row of a child, by name.
    public static void rows() {
        if (off) return;
        List<String> s = new List<String>();
        for (SObject r : Trigger.isDelete ? Trigger.old : Trigger.new) s.add((String) r.get('Name'));
        if (s.size() > 9) s = new List<String>{s.size() + ' rows'};
        events.add('R' + at() + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : Trigger.isDelete ? 'D' : 'N') + ' ' + String.join(s, ' '));
    }
    // Every parent with its old and new roll-up. A parent with a limit is
    // refused by the mode it holds.
    public static void parent(String kind) {
        if (off) return;
        Map<String, List<String>> names = new Map<String, List<String>>{'T' => new List<String>{'Total__c'}, 'M' => new List<String>{'Sum__c', 'Rsum__c'}, 'O' => new List<String>{'Rsum__c'}, 'U' => new List<String>{'Min__c'}, 'V' => new List<String>{'Fil__c'}, 'C' => new List<String>{'L2PrSum__c'}};
        List<String> s = new List<String>();
        String mode = kind == 'C' ? 'L2PrMode__c' : 'Mode__c', lim = kind == 'C' ? 'L2PrLimit__c' : 'Limit__c';
        for (Integer i = 0; i < Trigger.new.size(); i++) {
            SObject was = Trigger.old[i], now = Trigger.new[i];
            String e = '' + now.get('Name');
            for (String f : names.get(kind)) e += ' ' + was.get(f) + '>' + now.get(f);
            s.add(e);
            if (kind == 'U' || kind == 'V' || now.get(lim) == null || (Decimal) now.get(lim) > 9000) continue;
            String how = (String) now.get(mode);
            if (Trigger.isBefore) {
                if (how == 'before') now.addError('before no');
                if (how == 'beforeField') now.addError(lim, 'before no');
                if (how == 'fix') { now.put(lim, 9999); now.put('Low__c', -9999); }
            } else {
                if (how == 'after') now.addError('after no');
                if (how == 'afterField') now.addError(lim, 'after no');
                if (how == 'throw') throw new IllegalArgumentException('after threw');
            }
        }
        if (kind == 'M' && Trigger.isBefore) for (SObject now : Trigger.new) if (now.get('Mode__c') == 'break') { now.put(lim, 0); now.put('Low__c', 0); }
        events.add(kind + at() + ' ' + String.join(s, ', '));
    }
}
