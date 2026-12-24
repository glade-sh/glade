@IsTest private class CxVf {
 static Exception caught() { try { new PageReference('/apex/ContentProbe').getContent(); } catch (VisualforceException e) { return e; } return null; }
 static String s(String route, Object x) { try { String out;
   if (route == 'ser') out = JSON.serialize(x);
   else { JSONGenerator g = JSON.createGenerator(false); if (route == 'genField') { g.writeStartObject(); g.writeObjectField('e', x); g.writeEndObject(); } else g.writeObject(x); out = g.getAsString(); }
   return route + '=' + (out == null ? 'NULL' : out.left(300)); } catch (Exception e) { return route + '=' + e.getTypeName() + ' ' + e.getMessage().left(200); } }
 @IsTest static void probe() { Exception x = caught(); System.assertNotEquals(null, x); List<String> o = new List<String>{x.getTypeName() + ' ' + x.getMessage()}; for (String r : new List<String>{'ser', 'genObj', 'genField'}) o.add(s(r, x)); System.assert(false, 'CX|\n' + String.join(o, '\n')); }
}
