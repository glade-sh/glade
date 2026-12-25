public class PlfCookies {
    public static String run() { List<String> t = new List<String>(); PageReference page = new PageReference('/apex/none'); page.setCookies(new List<Cookie>{ new Cookie('a', '1', null, -1, false) }); Map<String, Cookie> c = page.getCookies(); page.setCookies(new List<Cookie>{ new Cookie('b', '1', null, -1, false) }); t.add('takenBeforeSet=' + (c.size())); c.clear(); t.add('afterClear=' + (page.getCookies().size())); return String.join(t, ' '); }
}
