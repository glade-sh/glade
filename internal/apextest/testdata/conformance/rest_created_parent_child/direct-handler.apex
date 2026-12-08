RestContext.request = new RestRequest();
RestContext.request.requestBody = Blob.valueOf('{"name":"Handler control"}');
RestContext.response = new RestResponse();
ProbeCreateEndpoint.createRows();
System.assertEquals(201, RestContext.response.statusCode);
