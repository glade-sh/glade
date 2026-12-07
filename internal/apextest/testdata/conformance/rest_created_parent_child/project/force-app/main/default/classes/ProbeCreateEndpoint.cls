@RestResource(urlMapping='/SyntheticCreate/*')
global class ProbeCreateEndpoint {
    @HttpPost
    global static void createRows() {
        Map<String, Object> body = (Map<String, Object>) JSON.deserializeUntyped(
            RestContext.request.requestBody.toString());
        Account a = new Account(Name = (String) body.get('name'));
        insert a;
        insert new Contact(LastName = 'Child row', AccountId = a.Id);
        RestContext.response.statusCode = 201;
    }
}
