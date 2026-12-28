public class R55Own {
  public static String one(String holder, String owner, String field, Boolean dynamicTarget, Boolean strict) {
    String body = owner == null ? '' : '"attributes":{"type":"' + owner + '"}';
    if (field != null) body += (body == '' ? '' : ',') + '"' + field + '":"x"';
    String doc = '{"attributes":{"type":"' + holder + '"},"Owner":{' + body + '}}';
    Type t = dynamicTarget ? SObject.class : Type.forName(holder);
    try {
      SObject r = (SObject) (strict ? JSON.deserializeStrict(doc, t) : JSON.deserialize(doc, t));
      SObject o = r.getSObject('Owner');
      return 'OK ' + (o == null ? '~' : String.valueOf(o.getSObjectType())) + ' ' + JSON.serialize(o);
    } catch (Exception e) {
      String m = e.getMessage();
      if (m.startsWith('Cannot deserialize instance of <unknown> from null value')) m = 'U';
      return 'EX ' + e.getTypeName() + ' ' + m.left(90);
    }
  }
  public static String run(String holder, String field, List<String> owners) {
    String out = '';
    for (String o : owners) out += o + '=' + one(holder, o, field, false, false) + '\n';
    return out + 'END';
  }
}
