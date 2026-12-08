public class Int6OwnerJsonSaved { public static void observe() {
try { Task row = (Task)JSON.deserialize('{"attributes":{"type":"Task"},"Owner":{"attributes":{"type":"User"},"FirstName":"INT6"}}', Task.class);
SObject owner = row.getSObject('Owner');
System.debug(LoggingLevel.ERROR, 'INT6|rv-r4g1s1-last-10|Task-User|' + JSON.serialize(new List<Object>{owner == null ? null : String.valueOf(owner.getSObjectType()), JSON.serialize(row)})); } catch (Exception e) { System.debug(LoggingLevel.ERROR, 'INT6|rv-r4g1s1-last-10|Task-User|' + JSON.serialize(new List<Object>{e.getTypeName(), e.getMessage()})); }
} }