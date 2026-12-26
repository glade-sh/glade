String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        ++Inc.getter[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n++x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        --Inc.getter[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n--x: ' + r + ' ' + Inc.getKept() + ' asked ' + asked;
}
System.assert(false, rows);
