String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.lists.get('a')[0]++;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx++: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.lists.get('a')[0]--;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx--: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.lists.get('a')[0] += 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx += 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.lists.get('a')[0] -= 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx -= 2: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.lists.get('a')[0] = 7;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx = 7: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
System.assert(false, rows);
