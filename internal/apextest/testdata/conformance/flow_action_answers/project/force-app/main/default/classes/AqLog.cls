public class AqLog {
    public static List<String> calls = new List<String>();
    public static String show(String v) {
        if (v == null) return 'null'; if (v == '') return 'empty text';
        if (v.startsWith('http')) return 'URL, path ' + v.substringAfter('//').substringAfter('/').replace(UserInfo.getOrganizationId(), 'ORGID18').replace(UserInfo.getOrganizationId().left(15), 'ORGID15');
        if (v == UserInfo.getOrganizationId()) return 'the organization Id, 18 characters';
        if (v == UserInfo.getOrganizationId().left(15)) return 'the organization Id, 15 characters';
        if (v.length() > 30 && v.contains('-')) return 'text of length ' + v.length() + ' with dashes';
        return 'length ' + v.length() + ' "' + v + '"';
    }
    public static String end(String head) { return 'OBS ' + head + ' | calls ' + calls.size() + (calls.isEmpty() ? '' : ': ' + String.join(calls, ' // ')); }
}
