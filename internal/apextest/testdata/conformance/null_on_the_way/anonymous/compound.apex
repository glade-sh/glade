String rows = 'ROWS';
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nplus: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nplus, deeper: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.n -= Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nminus: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.label += Way.text();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntext: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.prop += Way.text();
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
        Way x;
        x.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull variable: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.kept = null;
        Way.kept.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull static: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.noneGetter.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ngetter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.none().n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmethod that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.n += Way.boom();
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
        x.n = null;
        x.n += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull number in the field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.label = null;
        x.label += Way.text();
        r = x.label;
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull text in the field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers[Way.index()] += Way.value();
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
        x.numbers[Way.index()] += Way.value();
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
        List<Integer> l = new List<Integer>{ null };
        l[Way.index()] += Way.value();
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull number in the list: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>();
        l[Way.index()] += Way.value();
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
        x.next.n++;
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nincrement: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        ++x.next.n;
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nincrement before: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.n++;
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nincrement, deeper: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.numbers[Way.index()]++;
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nincrement of a list element: ' + r + ' [' + Way.trail + ']';
}
System.assert(false, rows);
