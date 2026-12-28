trigger FieldReceiver on Account (before insert) {
    String action = Trigger.new[0].Name;
    String text = 'start';
    Integer qty = 1;
    static Object readText() { return text; }
    static void checkPair(Object a, Object b, Object expected, Object last) {
        System.assertEquals(expected, a);
        System.assertEquals(last, b);
    }
    if (action == 'alone') {
        this.text = 'changed';
    }
    if (action == 'identity') {
        Object original = this; this.text = 'changed'; Object stored = text; System.assert(original === stored);
    }
    if (action == 'viaMethod') {
        this.text = 'changed'; Object stored = readText(); Object original = this; System.assert(original === stored);
    }
    if (action == 'restored') {
        this.text = 'changed'; text = 'normal'; System.assertEquals('normal', text);
    }
    if (action == 'readFirst') {
        Object original = this; checkPair(this.text, 'start', 'start', 'start');
    }
    if (action == 'readSecond') {
        Object original = this; checkPair('before', this.text, original, 'start');
    }
    if (action == 'readThird') {
        Object original = this; checkPair('before', 'middle', this.text, 'start');
    }
    if (action == 'threeArgs') {
        System.assertEquals('start', this.text, 'same');
    }
    if (action == 'notEqual') {
        System.assertNotEquals('other', this.text);
    }
    if (action == 'compareText') {
        this.text = 'changed'; Boolean ok = text == 'changed';
    }
    if (action == 'compareInt') {
        this.qty = 2; Boolean ok = qty == 2;
    }
    if (action == 'greaterInt') {
        this.qty += 2; Boolean ok = qty > 0;
    }
    if (action == 'numericIdentity') {
        Object original = this; this.qty++; Object stored = qty; System.assert(original === stored);
    }
    if (action == 'directRead') {
        System.assertEquals('start', this.text);
    }
    if (action == 'typedRead') {
        String actual = this.text; System.assertEquals('start', actual);
    }
    if (action == 'plain') {
        System.assertEquals('start', text);
    }
}
