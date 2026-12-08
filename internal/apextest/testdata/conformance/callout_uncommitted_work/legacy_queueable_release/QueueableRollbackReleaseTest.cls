@IsTest private class QueueableRollbackReleaseTest {
      private class Reply implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest request) {
          HttpResponse response = new HttpResponse();
          response.setStatusCode(204);
          return response;
        }
      }
      @IsTest static void queue() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        Test.startTest();
        System.enqueueJob(new QueueableRollbackRelease());
        Test.stopTest();
        Account output = [SELECT Name FROM Account LIMIT 1];
        System.assert(false, 'FOLD10_HTTP=' + output.Name);
      }
    }