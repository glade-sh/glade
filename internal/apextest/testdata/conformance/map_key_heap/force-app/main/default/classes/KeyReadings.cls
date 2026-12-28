public class KeyReadings {
    public class Plain {
        public Integer code;
        public Plain(Integer n) { code = n; }
    }
    public class ByCode {
        public Integer code;
        public ByCode(Integer n) { code = n; }
        public Boolean equals(Object o) { return o instanceof ByCode && code == ((ByCode)o).code; }
        public Integer hashCode() { return code; }
    }
    public enum Shade {
        Tone0, Tone1, Tone2, Tone3, Tone4, Tone5, Tone6, Tone7, Tone8, Tone9,
        Tone10, Tone11, Tone12, Tone13, Tone14, Tone15, Tone16, Tone17, Tone18, Tone19,
        Tone20, Tone21, Tone22, Tone23, Tone24, Tone25, Tone26, Tone27, Tone28, Tone29,
        Tone30, Tone31, Tone32, Tone33, Tone34, Tone35, Tone36, Tone37, Tone38, Tone39,
        Tone40, Tone41, Tone42, Tone43, Tone44, Tone45, Tone46, Tone47, Tone48, Tone49,
        Tone50, Tone51, Tone52, Tone53, Tone54, Tone55, Tone56, Tone57, Tone58, Tone59,
        Tone60, Tone61, Tone62, Tone63, Tone64, Tone65, Tone66, Tone67, Tone68, Tone69,
        Tone70, Tone71, Tone72, Tone73, Tone74, Tone75, Tone76, Tone77, Tone78, Tone79,
        Tone80, Tone81, Tone82, Tone83, Tone84, Tone85, Tone86, Tone87, Tone88, Tone89,
        Tone90, Tone91, Tone92, Tone93, Tone94, Tone95, Tone96, Tone97, Tone98, Tone99
    }
    public static String plainKeys() {
        String result = 'plain';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Plain> keys = new List<Plain>();
            for (Integer i = 0; i < n; i++) keys.add(new Plain(i));
            Map<Plain,Integer> keyed = new Map<Plain,Integer>();
            Set<Plain> uniqueKeys = new Set<Plain>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String customKeys() {
        String result = 'custom';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<ByCode> keys = new List<ByCode>();
            for (Integer i = 0; i < n; i++) keys.add(new ByCode(i));
            Map<ByCode,Integer> keyed = new Map<ByCode,Integer>();
            Set<ByCode> uniqueKeys = new Set<ByCode>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String freshKeys() {
        String result = 'fresh';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Account> keys = new List<Account>();
            for (Integer i = 0; i < n; i++) keys.add(new Account(Name = 'Row' + i));
            Map<Account,Integer> keyed = new Map<Account,Integer>();
            Set<Account> uniqueKeys = new Set<Account>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String savedKeys() {
        List<Account> records = new List<Account>();
        for (Integer i = 0; i < 200; i++) records.add(new Account(Name = 'Row' + i));
        insert records;
        String result = 'saved';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Account> keys = new List<Account>();
            for (Integer i = 0; i < n; i++) keys.add(records[i]);
            Map<Account,Integer> keyed = new Map<Account,Integer>();
            Set<Account> uniqueKeys = new Set<Account>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String queriedKeys() {
        List<Account> records = new List<Account>();
        for (Integer i = 0; i < 200; i++) records.add(new Account(Name = 'Row' + i));
        insert records;
        records = [SELECT Id, Name FROM Account WHERE Id IN :records];
        String result = 'queried';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Account> keys = new List<Account>();
            for (Integer i = 0; i < n; i++) keys.add(records[i]);
            Map<Account,Integer> keyed = new Map<Account,Integer>();
            Set<Account> uniqueKeys = new Set<Account>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String idsKeys() {
        List<Account> records = new List<Account>();
        for (Integer i = 0; i < 200; i++) records.add(new Account(Name = 'Row' + i));
        insert records;
        String result = 'ids';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Id> keys = new List<Id>();
            for (Integer i = 0; i < n; i++) keys.add(records[i].Id);
            Map<Id,Integer> keyed = new Map<Id,Integer>();
            Set<Id> uniqueKeys = new Set<Id>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
    public static String shadesKeys() {
        List<Shade> tones = Shade.values();
        String result = 'shades';
        for (Integer n : new List<Integer>{1,10,200}) {
            List<Shade> keys = new List<Shade>();
            for (Integer i = 0; i < n; i++) keys.add(tones[Math.mod(i,100)]);
            Map<Shade,Integer> keyed = new Map<Shade,Integer>();
            Set<Shade> uniqueKeys = new Set<Shade>();
            Integer a = 0, b = 0, d = 0, e = 0, g = 0;
            Limits.getHeapSize();
            a = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) keyed.put(keys[i], i);
            b = Limits.getHeapSize();
            for (Integer i = 0; i < n; i++) uniqueKeys.add(keys[i]);
            d = Limits.getHeapSize();
            keys.clear();
            e = Limits.getHeapSize();
            uniqueKeys.clear();
            g = Limits.getHeapSize();
            result += '|' + keyed.size() + ':' + a + ',' + b + ',' + d + ',' + e + ',' + g;
        }
        return result;
    }
}
