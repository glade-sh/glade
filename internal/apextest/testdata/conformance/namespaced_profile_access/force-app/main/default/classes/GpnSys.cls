@IsTest private class GpnSys {
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(150); }
 static void go(String p,Boolean mk){ User u=GpnPfUtil.actor(p,mk); List<String> r=new List<String>(); System.runAs(u){ for(String k:GpnPfUtil.CORE){ String s=k+'='; SObject x=GpnPfUtil.rec(k); String f=k=='case'?'Subject':(k=='contact'||k=='lead'?'LastName':'Name');
   try{ Database.insert(x,AccessLevel.SYSTEM_MODE); s+='ok'; }catch(Exception e){ s+=err(e); r.add(s); continue; }
   try{ SObject y=x.getSObjectType().newSObject(x.Id); y.put(f,'z'); Database.update(y,AccessLevel.SYSTEM_MODE); s+=' ok'; }catch(Exception e){ s+=' '+err(e); }
   try{ s+=' '+Database.query('SELECT Id,'+f+' FROM '+k+' WITH SYSTEM_MODE LIMIT 1').size(); }catch(Exception e){ s+=' '+err(e); }
   try{ Database.delete(x.getSObjectType().newSObject(x.Id),AccessLevel.SYSTEM_MODE); s+=' ok'; }catch(Exception e){ s+=' '+err(e); } r.add(s); } }
  System.assert(false,'SYS|'+p+(mk?' +mk':'')+'\n'+String.join(r,'\n')); }
 @IsTest static void s0() { go('System Administrator',false); }
 @IsTest static void s1() { go('Standard User',false); }
 @IsTest static void s2() { go('Marketing User',false); }
 @IsTest static void s3() { go('Contract Manager',false); }
 @IsTest static void s4() { go('Solution Manager',false); }
 @IsTest static void s5() { go('Standard Platform User',false); }
}
