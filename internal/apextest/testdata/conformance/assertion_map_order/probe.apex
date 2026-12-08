Map<String,Object> m = new Map<String,Object>();
m.put('alpha', 1); m.put('beta', 2);
System.debug('CASE_forward=' + JSON.serialize(m));
Map<String,Object> n = new Map<String,Object>();
n.put('beta', 2); n.put('alpha', 1);
System.debug('CASE_reverse=' + JSON.serialize(n));
Map<String,Object> nestedMap = new Map<String,Object>(); nestedMap.put('alpha', 1); nestedMap.put('beta', 2);
Map<String,Object> outerMap = new Map<String,Object>(); outerMap.put('inner',nestedMap);
System.debug('CASE_nested=' + JSON.serialize(outerMap));
Map<String,Object> one = new Map<String,Object>(); one.put('alpha',1);
System.debug('CASE_boundary=' + JSON.serialize(one));
Map<String,Object> invalid = new Map<String,Object>(); invalid.put(null,1);
try { System.debug('CASE_reject=' + JSON.serialize(invalid)); } catch (Exception e) { System.debug('CASE_reject=' + e.getTypeName() + '|' + e.getMessage()); }

Map<String,Object> left = new Map<String,Object>{'leaf' => 1, 'stem' => 2};
Map<String,Object> right = new Map<String,Object>{'stem' => 2, 'leaf' => 1};
String leftJSON = JSON.serialize(left);
String rightJSON = JSON.serialize(right);
right.put('stem', 3);
System.debug('CASE_literalForward=' + leftJSON);
System.debug('CASE_literalReverse=' + rightJSON);
System.debug('CASE_encodedForward=' + EncodingUtil.urlEncode(leftJSON, 'UTF-8'));
System.debug('CASE_encodedReverse=' + EncodingUtil.urlEncode(rightJSON, 'UTF-8'));
System.debug('CASE_literalUpdate=' + JSON.serialize(right));

String separators = String.fromCharArray(new List<Integer>{8232,8233});
String literalEscape = String.fromCharArray(new List<Integer>{92}) + 'u2028';
Map<String,Object> unicodeMap = new Map<String,Object>{separators => 1, literalEscape => 2, 'leaf' => separators};
System.debug('CASE_unicodeCompact=' + EncodingUtil.urlEncode(JSON.serialize(unicodeMap), 'UTF-8'));
System.debug('CASE_unicodePretty=' + EncodingUtil.urlEncode(JSON.serializePretty(unicodeMap), 'UTF-8'));
