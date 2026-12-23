// Loops of ordinary object-oriented Apex beside a heap that keeps growing.
// Each method writes or reads in a way whose receiver is only known when the
// call is dispatched, or calls platform methods that write nothing.
public class HeapGrowthShapes {
    public class Row {
        public String name;
        public Integer position;
        public Row(String name, Integer position) {
            this.name = name;
            this.position = position;
        }
    }
    public enum Level { LOW, HIGH }

    // The bodies of the initializers run Apex between the literal ones.
    private List<Row> rows = new List<Row>();
    public String label = 'a literal initializer that follows an initializer with a body';
    private Map<String, Row> byName = new Map<String, Row>();
    public String note = 'another literal initializer after another body, long enough to notice';
    private Level grade = Level.LOW;
    private HttpRequest request = new HttpRequest();

    public HeapGrowthShapes fill(Integer size) {
        for (Integer i = 0; i < size; i++) {
            rows.add(new Row('seed' + i, i));
        }
        return this;
    }

    public Integer implicitFields(Integer n) {
        for (Integer i = 0; i < n; i++) {
            Row row = new Row('r' + i, i);
            rows.add(row);
            byName.put(row.name, row);
        }
        return rows.size() + byName.size();
    }

    public Integer otherClassStatics(Integer n) {
        Integer hits = 0;
        for (Integer i = 0; i < n; i++) {
            if (HeapGrowthRegistry.names.contains('n' + Math.mod(i, 5))) {
                hits++;
            }
            if (HeapGrowthRegistry.byName.get('missing' + i) != null) {
                hits++;
            }
            hits += HeapGrowthRegistry.level.ordinal();
        }
        return hits;
    }

    public Integer staticMapWrites(Integer n) {
        for (Integer i = 0; i < n; i++) {
            HeapGrowthRegistry.byName.put('s' + i, new Row('s' + i, i));
        }
        return HeapGrowthRegistry.byName.size();
    }

    public Integer describeReads(Integer n) {
        Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe();
        List<String> labels = new List<String>();
        for (Integer i = 0; i < n; i++) {
            Schema.SObjectType type = types.get(Math.mod(i, 2) == 0 ? 'account' : 'contact');
            Schema.DescribeSObjectResult result = type.getDescribe();
            if (result.isCreateable()) {
                labels.add((result.getLabel() + i).toLowerCase());
            }
        }
        return labels.size();
    }

    public Integer immutableReceivers(Integer n) {
        Date day = Date.newInstance(2026, 1, 1);
        Integer total = 0;
        for (Integer i = 0; i < n; i++) {
            Date later = day.addDays(i);
            total += later.month() + grade.ordinal() + grade.name().length();
        }
        return total;
    }

    public Integer recordReads(Integer n) {
        Schema.SObjectType type = Account.SObjectType;
        List<SObject> records = new List<SObject>();
        for (Integer i = 0; i < n; i++) {
            SObject record = type.newSObject();
            record.put('Name', 'a' + i);
            if (record.getSObjectType() == type && record.getPopulatedFieldsAsMap().containsKey('Name')) {
                records.add(record);
            }
        }
        return records.size();
    }

    public Integer keySetUpdates(Integer n) {
        for (Integer i = 0; i < n; i++) {
            byName.put('k' + i, new Row('k' + i, i));
        }
        for (String key : byName.keySet()) {
            byName.put(key, new Row(key, 0));
        }
        return byName.size();
    }

    public Integer platformReceiver(Integer n) {
        for (Integer i = 0; i < n; i++) {
            request.setHeader('X-Row', 'value ' + i);
        }
        return request.getHeader('X-Row').length();
    }

    public Integer helperFrames(Integer n) {
        Integer total = 0;
        for (Integer i = 0; i < n; i++) {
            total += countOf(rows, i);
        }
        return total;
    }

    // Each pass logs once, and the logger reads the heap.
    public Integer occasionalReads(Integer n) {
        Integer total = 0;
        for (Integer i = 0; i < n; i++) {
            for (Integer k = 0; k < 10; k++) {
                total += countOf(rows, k);
            }
            log('pass ' + i);
        }
        return total;
    }

    private static void log(String text) {
        System.debug(LoggingLevel.FINEST, text + ', heap ' + Limits.getHeapSize());
    }

    // The loop the exact account was built for: a reading after every row.
    public Integer readsPerRow(Integer n) {
        List<Account> records = new List<Account>();
        Integer heap = 0;
        for (Integer i = 0; i < n; i++) {
            records.add(new Account(Name = 'a' + i));
            heap = Limits.getHeapSize();
        }
        return heap;
    }

    private static Integer countOf(List<Row> items, Integer i) {
        Integer size = items.size();
        return size > i ? 1 : 0;
    }
}
