Test.setMock(HttpCalloutMock.class, new __SWEEP_HELPER__Mock());
Savepoint sp = Database.setSavepoint();
insert new Account(Name = 'glade-swp-callout');
Database.rollback(sp);
try {
  HttpRequest req = new HttpRequest();
  req.setEndpoint('http://glade.example/mock');
  req.setMethod('GET');
  new Http().send(req);
  observed = 'CORB_SWP|CALLOUT_OK';
} catch (Exception e) {
  observed = 'CORB_SWP|' + e.getTypeName() + ':' + e.getMessage();
}
