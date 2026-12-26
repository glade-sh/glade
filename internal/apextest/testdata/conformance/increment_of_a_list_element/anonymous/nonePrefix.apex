String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        ++Inc.none[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n++x: ' + r + ' ' + '' + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        --Inc.none[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n--x: ' + r + ' ' + '' + ' asked ' + asked;
}
System.assert(false, rows);
