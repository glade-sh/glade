// Captured in anonymous Apex on 2026-11-30 at APIs 62.0, 67.0 and 68.0.
// The results record the UTF-16 code unit after reading each serialized Id back.
String source = '{"attributes":{"type":"Account"},"Id":"00100000000000\\ud800"}';
Account record = (Account) JSON.deserialize(source, Account.class);
Id extracted = record.Id;
String objectWire = JSON.serialize(record);
String idWire = JSON.serialize(extracted);
Account restored = (Account) JSON.deserialize(objectWire, Account.class);
String restoredId = (String) JSON.deserializeUntyped(idWire);
System.debug('CAP|json_id|' + JSON.serialize(new Map<String, Integer>{
    'sobject' => String.valueOf(restored.Id).charAt(14),
    'extracted' => restoredId.charAt(14)
}));
