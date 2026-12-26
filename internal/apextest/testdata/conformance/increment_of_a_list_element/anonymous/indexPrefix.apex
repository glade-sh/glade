String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        ++Inc.plain[Inc.index()];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n++x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        --Inc.plain[Inc.index()];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n--x: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
System.assert(false, rows);
