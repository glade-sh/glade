@IsTest private class L2Prof {
 @IsTest static void order(){ List<String> r=new List<String>();
  for(String q:new List<String>{'SELECT Name FROM Profile WHERE UserType=\'Standard\'','SELECT Name FROM Profile','SELECT Name,UserType FROM Profile WHERE UserType=\'Standard\' ORDER BY Id','SELECT Name FROM Profile WHERE UserType=\'Standard\' LIMIT 5','SELECT Name FROM Profile WHERE UserType IN (\'Standard\')','SELECT Name FROM Profile WHERE UserType!=\'Guest\'','SELECT Name FROM Profile WHERE UserLicense.Name=\'Salesforce\'','SELECT Name FROM Profile ORDER BY Id','SELECT Name FROM Profile WHERE Name LIKE \'S%\''}){ List<String> n=new List<String>(); for(SObject s:Database.query(q)) n.add((String)s.get('Name')); r.add(q+' -> '+String.join(n,'|')); }
  System.assert(false,'PROF|'+String.join(r,'\n')); }
}
