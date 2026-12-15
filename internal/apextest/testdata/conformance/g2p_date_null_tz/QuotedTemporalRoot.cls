@IsTest private class QuotedTemporalRoot {
 @IsTest static void observe() {
  List<String> rows=new List<String>();
  try { rows.add(JSON.serialize(JSON.deserialize('"null"',Datetime.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserialize('"2000-01-01T00:00:00.000Z"',Datetime.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserializeStrict('"null"',Datetime.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserializeStrict('"2000-01-01T00:00:00.000Z"',Datetime.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserialize('"null"',Time.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserialize('"12:34:56.789Z"',Time.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserializeStrict('"null"',Time.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  try { rows.add(JSON.serialize(JSON.deserializeStrict('"12:34:56.789Z"',Time.class))); }
  catch(Exception e) { rows.add('EXC|' + e.getTypeName() + '|' + e.getMessage()); }
  System.assert(false,'OBS|'+JSON.serialize(rows));
 }
}
