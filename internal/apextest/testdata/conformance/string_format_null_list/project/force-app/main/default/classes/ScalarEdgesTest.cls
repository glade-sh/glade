@IsTest private class ScalarEdgesTest {
 @IsTest static void null_format() {
  Map<String,Object> observed=new Map<String,Object>(); List<Object> values=null;
  for(String pattern:new List<String>{'plain','{0}','{1}','before {0} after','prefix {0} suffix','{'}) {
   try {observed.put(pattern,String.format(pattern,values));}
   catch(Exception e){observed.put(pattern,e.getTypeName()+':'+e.getMessage());}
  }
  System.assert(false,'OBSERVED|null_format|'+JSON.serialize(observed));
 }
 @IsTest static void format_controls() {
  Map<String,Object> observed=new Map<String,Object>(); List<Object> values=null; List<String> stringsList=null;
  for(String pattern:new List<String>{'\'quoted\' {0}','{bad}','{0,number}','}','{0,number,#.0}','{0,choice,0#{1}|1#x}','\'{0}\''}) {
   try{observed.put(pattern,String.format(pattern,values));}catch(Exception e){observed.put(pattern,e.getTypeName()+':'+e.getMessage());}
  }
  try{observed.put('stringsList',String.format('prefix {0}',stringsList));}catch(Exception e){observed.put('stringsList',e.getTypeName());}
  try{observed.put('literalNull',String.format('prefix {0}',null));}catch(Exception e){observed.put('literalNull',e.getTypeName());}
  System.assert(false,'OBSERVED|format_controls|'+JSON.serialize(observed));
 }
}
