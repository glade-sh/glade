@RestResource(urlMapping='/SyntheticStatus/*')
global class ProbeStatusEndpoint {
    @HttpPatch
    global static void updateStatus() {
        RestContext.response.addHeader('X-Probe-URI', RestContext.request.requestURI);
        RestContext.response.addHeader('X-Probe-Resource', RestContext.request.resourcePath);
        RestContext.response.addHeader('X-Probe-Mode', RestContext.request.params.get('mode'));
        Map<String,Object> body = (Map<String,Object>)JSON.deserializeUntyped(
            RestContext.request.requestBody.toString());
        Account record = new Account(Id=Id.valueOf((String)body.get('id')),
                                     Description='Updated');
        Database.SaveResult outcome = Database.update(record, false);
        RestContext.response.statusCode = outcome.isSuccess() ? 204 : 400;
    }
}
