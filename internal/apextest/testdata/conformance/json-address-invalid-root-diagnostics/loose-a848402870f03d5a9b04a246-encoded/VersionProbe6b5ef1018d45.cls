@IsTest private class VersionProbe6b5ef1018d45 {
    @IsTest static void probe() {
List<String> cases = new List<String>{
  '{"bogus":"x"}',
  '{"bogus":"xyz"}',
  '{"bogus": 12345}',
  '{"city":"A","bogus":true,"z":1}',
  '{"city":"A",\n "bogus":"x"}',
  '{"bogus":null}',
  '{"bogus":{"a":1}}',
  '[1]',
  '"s"'
};
for (String c : cases) {
  try { JSON.deserialize(c, Address.class); System.debug(EncodingUtil.base64Encode(Blob.valueOf(String.valueOf('OBS|' + c.replace('\n','~') + '|OK')))); }
  catch (Exception e) { System.debug(EncodingUtil.base64Encode(Blob.valueOf(String.valueOf('OBS|' + c.replace('\n','~') + '|' + e.getTypeName() + '|' + e.getMessage())))); }
}

    }
}
