String rows = 'ROWS';
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers.add(Way.value());
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist add: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers.add(Way.index(), Way.value());
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist add at an index: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.numbers = null;
        x.numbers.add(Way.value());
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist add, the list itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.numbers.get(Way.index());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist get: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers.set(Way.index(), Way.value());
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist set: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.numbers.remove(Way.index());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist remove: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers.addAll(new List<Integer>{ Way.value() });
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist addAll: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.numbers.size();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist size: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.words.add(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nset add: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.words.contains(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nset contains: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.byName.put(Way.text(), Way.value());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmap put: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.byName = null;
        r = '' + x.byName.put(Way.text(), Way.value());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmap put, the map itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.byName.get(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmap get: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.byName.containsKey(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmap containsKey: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.label.indexOf(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntext indexOf: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.label.replace(Way.text(), Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntext replace: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.label.equals(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntext equals: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.label = null;
        r = '' + x.label.indexOf(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntext itself null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.label = null;
        r = '' + x.label.trim().indexOf(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nchained text: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.label = null;
        r = '' + x.label.replace(Way.text(), 'y').trim();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nchained text, the first call has the argument: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.day.addDays(Way.value());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ndate addDays: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.n.format() + Way.text();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnumber format: ' + r + ' [' + Way.trail + ']';
}
System.assert(false, rows);
