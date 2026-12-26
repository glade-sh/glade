String rows = 'ROWS';
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ncontrol, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next = new Way('b');
        r = '' + x.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ncontrol, nothing is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntwo fields after a null field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next = new Way('b');
        r = '' + x.next.next.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nnull in the middle: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x;
        r = '' + x.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null variable: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.kept = null;
        r = '' + Way.kept.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null static: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way.property = null;
        r = '' + Way.property.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a null static property: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        r = '' + Way.noneGetter.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a getter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.noneOwn.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of an own getter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        r = '' + Way.noneGetter.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nreceiver is a getter that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        r = '' + Way.none().next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of a method that gives null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        r = '' + new Way('a').next.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nfield of new: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.bareCall();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nunqualified field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.thisCall();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthis field: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new WayOther('a');
        r = '' + x.next.next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nstatic type is the base class: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.self().told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmethod of a null field gives the receiver: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x;
        r = '' + x.self().told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nmethod of a null variable gives the receiver: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + ((Way) x.next).next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ncast on the way: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.next.next).told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nparentheses: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.n == 1 ? x.next : x).next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nternary on the way: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.next ?? x.next).next.told(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ncoalesce on the way: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.told(Way.boomText());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthe argument throws: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.told(Way.boomText());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthe argument throws, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.told(x.swapNext());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nthe argument fills the field on the way: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.told2(Way.text(), Way.value());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ntwo arguments: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + Way.pair(Way.text(), x.next.next.told(Way.value()));
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\ncall inside an argument: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + Way.pair(x.next.next.label, Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nargument after the failing one: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.next.equals(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nequals of a class without one: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.equals(Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nequals, the receiver itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.label + Way.text();
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nleft of a plus: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.next.label == Way.text());
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nleft of a comparison: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + (x.next.n == 1 && Way.value() == 5);
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nleft of and: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        r = '' + x.next.numbers[Way.index()];
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist read: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.numbers = null;
        r = '' + x.numbers[Way.index()];
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nlist read, the list itself is null: ' + r + ' [' + Way.trail + ']';
}
{
    Way.trail = '';
    String r = '';
    try {
        Way x = new Way('a');
        x.next.next.quiet(Way.text());
        r = 'done';
    } catch (Exception e) {
        r += Way.said(e);
    }
    rows += '\nvoid method: ' + r + ' [' + Way.trail + ']';
}
System.assert(false, rows);
