String rows = 'ROWS';
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.one.n++;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField x++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.one.n--;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField x--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        ++Two.one.n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField ++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        --Two.one.n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField --x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.one.n += Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField x += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.one.n -= Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField x -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.one.n = Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nstaticGetterField x = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        t.own.n++;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField x++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        t.own.n--;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField x--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        ++t.own.n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField ++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        --t.own.n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField --x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        t.own.n += Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField x += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        t.own.n -= Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField x -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        t.own.n = Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nownGetterField x = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.amount++;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber x++: ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.amount--;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber x--: ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        ++Two.amount;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber ++x: ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        --Two.amount;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber --x: ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.amount += Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber x += value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.amount -= Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber x -= value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.amount = Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nnumber x = value(): ' + r + ' ' + Two.number() + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.getOne().n++;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField x++: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.getOne().n--;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField x--: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        ++Two.getOne().n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField ++x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        --Two.getOne().n;
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField --x: ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.getOne().n += Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField x += value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.getOne().n -= Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField x -= value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
{
    Two.start('same');
    Two t = new Two();
    String r = 'done';
    try {
        Two.getOne().n = Two.value();
    } catch (Exception e) {
        r = Two.said(e);
    }
    String log = Two.log.trim();
    rows += '\nmethodField x = value(): ' + r + ' ' + Two.kept.n + ' [' + log + ']';
}
System.assert(false, rows);
