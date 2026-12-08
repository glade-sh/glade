@IsTest private class MapOrderProbeTest {
 @IsTest static void observed() {
  Map<String,Object> a=new Map<String,Object>(); a.put('alpha',1); a.put('beta',2);
  System.assertEquals('{"beta":2,"alpha":1}',JSON.serialize(a));
  Map<String,Object> b=new Map<String,Object>(); b.put('beta',2); b.put('alpha',1);
  System.assertEquals('{"alpha":1,"beta":2}',JSON.serialize(b));
  Map<String,Object> c=new Map<String,Object>(); c.put('inner',a);
  System.assertEquals('{"inner":{"beta":2,"alpha":1}}',JSON.serialize(c));
  Map<String,Object> d=new Map<String,Object>(); d.put('alpha',1);
  System.assertEquals('{"alpha":1}',JSON.serialize(d));
  d.put(null,1); Boolean rejected=false;
  try { JSON.serialize(d); } catch(JSONException e) { rejected=true; }
  System.assertEquals(true,rejected);

  Map<String,Object> left = new Map<String,Object>{'leaf' => 1, 'stem' => 2};
  Map<String,Object> right = new Map<String,Object>{'stem' => 2, 'leaf' => 1};
  String leftJSON = JSON.serialize(left);
  String rightJSON = JSON.serialize(right);
  right.put('stem', 3);
  System.assertEquals('{"stem":2,"leaf":1}', leftJSON);
  System.assertEquals('{"leaf":1,"stem":2}', rightJSON);
  System.assertEquals('%7B%22stem%22%3A2%2C%22leaf%22%3A1%7D', EncodingUtil.urlEncode(leftJSON, 'UTF-8'));
  System.assertEquals('%7B%22leaf%22%3A1%2C%22stem%22%3A2%7D', EncodingUtil.urlEncode(rightJSON, 'UTF-8'));
  System.assertEquals('{"leaf":1,"stem":3}', JSON.serialize(right));

  String separators = String.fromCharArray(new List<Integer>{8232,8233});
  String literalEscape = String.fromCharArray(new List<Integer>{92}) + 'u2028';
  Map<String,Object> unicodeMap = new Map<String,Object>{separators => 1, literalEscape => 2, 'leaf' => separators};
  System.assertEquals('%7B%22leaf%22%3A%22%E2%80%A8%E2%80%A9%22%2C%22%5C%5Cu2028%22%3A2%2C%22%E2%80%A8%E2%80%A9%22%3A1%7D', EncodingUtil.urlEncode(JSON.serialize(unicodeMap), 'UTF-8'));
  System.assertEquals('%7B%0A++%22leaf%22+%3A+%22%E2%80%A8%E2%80%A9%22%2C%0A++%22%5C%5Cu2028%22+%3A+2%2C%0A++%22%E2%80%A8%E2%80%A9%22+%3A+1%0A%7D', EncodingUtil.urlEncode(JSON.serializePretty(unicodeMap), 'UTF-8'));
 }
}
