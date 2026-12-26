String rows = 'ROWS';
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x;
        x.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null variable: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x;
        x.next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a field of a null variable: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.kept = null;
        Way.kept.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null static: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.kept = null;
        Way.kept.next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a field of a null static: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.noneGetter.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a getter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.noneGetter.next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a field of a getter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.none().label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a method that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.none().next.label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a field of a method that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.bareSet();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nunqualified: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.thisSet();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthis: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.prop = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nproperty: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.setterText = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nproperty with a setter: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.setterText = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nproperty with a setter of a field of a field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next = Way.make();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nobject: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.label = Way.boomText();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthe value throws: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.label = Way.boomText();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthe value throws, deeper: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers[Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist element: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.numbers = null;
        x.numbers[Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist element, the list itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<Integer> l;
        l[Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist element, the variable is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers[Way.index()] = Way.boom();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist element, the value throws: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.none().numbers[Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist element of a method that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<List<Integer>> l;
        l[Way.index()][Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist in a null list: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<List<Integer>> l = new List<List<Integer>>{ null };
        l[Way.index()][Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull list in a list: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<Way> l = new List<Way>{ null };
        l[Way.index()].label = Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null element: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>();
        l[Way.index()] = Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nno such element: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.next.label = Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nassignment as a value: ' + r + ' [' + Way.trail + ']';
}
System.assert(false, rows);
