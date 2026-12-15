public class NvRollbackLegacy {public class Reply implements HttpCalloutMock {
				public HttpResponse respond(HttpRequest req) { return new HttpResponse(); }
			}
			public static String callAfterRollback() {
				Test.setMock(HttpCalloutMock.class,new Reply());
				Savepoint sp=Database.setSavepoint();
				insert new Account(Name='pending');
				Database.rollback(sp);
				HttpRequest req=new HttpRequest();
				req.setEndpoint('https://native.invalid');
				req.setMethod('GET');
				try { new Http().send(req); }
				catch(Exception e) {
					return e.getTypeName()+'|'+e.getMessage().contains('uncommitted work')+'|'+
						e.getMessage().contains('TestMethod')+'|'+e.getMessage().contains('Unauthorized endpoint');
				}
				return 'ok';
			}}