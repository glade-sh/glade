Object key = UserInfo.getUserId();
Map<String,String> m = new Map<String,String>();
Map<String,Object> view = m;
System.debug(view.remove(key));
