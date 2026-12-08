public class Int6OwnerJsonSaved { public static void observe() {
try { Case row = (Case)JSON.deserialize('{"attributes":{"type":"Case"},"Owner":{"attributes":{"type":"User"},"FirstName":"INT6"}}', Case.class);
SObject owner = row.getSObject('Owner');
System.debug(LoggingLevel.ERROR, 'INT6|rv-r4g1s1-last-10|Case-User|' + JSON.serialize(new List<Object>{owner == null ? null : String.valueOf(owner.getSObjectType()), JSON.serialize(row)})); } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-r4g1s1-last-10|Case-User|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
} }