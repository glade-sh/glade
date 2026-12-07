@RestResource(urlMapping='/SyntheticStatus/*')
global class ProbeStatusEndpoint {
    @HttpPatch
    global static void updateStatus() {
        Map<String,Object> body = (Map<String,Object>)JSON.deserializeUntyped(
            RestContext.request.requestBody.toString());
        Account record = new Account(Id=Id.valueOf((String)body.get('id')),
                                     Description='Updated');
        Database.SaveResult outcome = Database.update(record, false);
        RestContext.response.statusCode = outcome.isSuccess() ? 204 : 400;
    }
}
