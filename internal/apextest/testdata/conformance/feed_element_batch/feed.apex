Account a=new Account(Name='Reader');
insert a;
FeedItem x=new FeedItem(ParentId=a.Id,Body='one');
FeedItem y=new FeedItem(ParentId=a.Id,Body='two');
insert new List<FeedItem>{x,y};
List<String> o=new List<String>();
try {
 o.add('read='+ConnectApi.ChatterFeeds.getFeedElement(null,x.Id).body.text);
} catch(Exception e){o.add('read '+e.getTypeName()+' '+e.getMessage());}
for(List<String> ids:new List<List<String>>{new List<String>{x.Id},new List<String>{y.Id,x.Id},new List<String>{x.Id,y.Id,x.Id},new List<String>{},new List<String>{x.Id,a.Id},null}){
 try {
  List<ConnectApi.BatchResult> got=ConnectApi.ChatterFeeds.getFeedElementBatch(null,ids);
  o.add('size='+got.size());
  for(ConnectApi.BatchResult b:got) {
   if(b.isSuccess()) {
    ConnectApi.FeedElement entry=(ConnectApi.FeedElement)b.getResult();
    o.add(entry.body.text+':'+(entry.id==x.Id)+':'+(b.getError()==null)+':'+b.getErrorMessage()+':'+b.getErrorTypeName());
   } else o.add('fail:'+(b.getResult()==null)+':'+b.getErrorTypeName()+':'+b.getErrorMessage().replace(String.valueOf(a.Id),'ACCOUNT'));
  }
 }catch(Exception e){o.add(e.getTypeName()+' '+e.getMessage().replace(String.valueOf(a.Id),'ACCOUNT'));}
}
System.assert(false,String.join(o,'|'));
