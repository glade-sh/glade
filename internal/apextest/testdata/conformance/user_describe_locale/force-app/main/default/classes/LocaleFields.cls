public class LocaleFields { public static String read() {
Map<String,Schema.SObjectField> m = Schema.SObjectType.User.fields.getMap();
List<String> names = new List<String>();
for (Schema.SObjectField field : m.values()) names.add(field.getDescribe().getName());
names.sort();
Id me=UserInfo.getUserId();
Integer n=Database.query('SELECT '+String.join(names,',')+' FROM User WHERE Id=:me').size();
return UserInfo.getLocale()+'|'+UserInfo.getLanguage()+'|'+n+'|'+names.size()+'|'+String.join(names,',');
} }
