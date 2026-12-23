// Static fields that take a new collection, record or text again and again,
// and classes that write a static for the first time.
@IsTest
private class HeapStaticFieldsTest {
    private static List<String> names = new List<String>();
    private static Map<String, Integer> counts;
    private static Object last;
    private static Account current;
    private static String label = 'start';

    private class Holder {
        List<String> parts = new List<String>{ 'one', 'two' };
    }

    @IsTest static void replaced() {
        for (Integer i = 0; i < 150; i++) {
            names = new List<String>{ 'name ' + i, 'x'.repeat(i) };
            counts = new Map<String, Integer>{ 'a' => i, 'b' + i => i };
            current = new Account(Name = 'Account ' + i);
            label = Math.mod(i, 2) == 0 ? 'even' : 'an odd number';
        }
        System.assertEquals(2, names.size());
        System.assertEquals(2, counts.size());
        System.assertEquals('an odd number', label);
    }

    @IsTest static void changingKinds() {
        for (Integer i = 0; i < 60; i++) {
            if (Math.mod(i, 4) == 0) {
                last = null;
            } else if (Math.mod(i, 4) == 1) {
                last = new Holder();
            } else if (Math.mod(i, 4) == 2) {
                last = 'text '.repeat(i);
            } else {
                last = new List<Object>{ last, i };
            }
            label += i;
        }
        System.assertEquals(2, ((List<Object>) last).size());
    }

    @IsTest static void appended() {
        for (Integer i = 0; i < 150; i++) {
            names.add('item ' + i);
        }
        names.clear();
        names.addAll(new List<String>{ 'a', 'b' });
        System.assertEquals(2, names.size());
    }

    // A text this long is counted once however many fields hold it.
    @IsTest static void longTexts() {
        String text = 'long '.repeat(400);
        for (Integer i = 0; i < 10; i++) {
            label = text;
            last = label;
            label = 'short';
            last = i;
        }
        System.assertEquals(2000, text.length());
    }

    @IsTest static void firstWrites() {
        HeapWritesHolder.kept = new List<Lead>{ new Lead(LastName = 'First') };
        HeapStaticFields.one = 1;
        HeapStaticFields.items.add('second');
        HeapStaticFields.words.put('three', 3);
        HeapWritesHolder.instance.note('noted');
        System.assertEquals(2, HeapStaticFields.items.size());
        System.assertEquals(4, HeapStaticFields.words.size());
    }
}
