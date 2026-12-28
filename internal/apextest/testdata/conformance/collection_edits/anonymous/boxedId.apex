Object key = UserInfo.getUserId();
Map<Id,String> m = new Map<Id,String>();
Map<Id,Object> view = m;
System.debug(view.remove(key));
