@RestResource(urlMapping='/SyntheticStatusCount/*')
global class ProbeStatusCountEndpoint {
    @HttpPatch
    global static Integer updateStatus() {
        String requestPath = RestContext.request.requestURI;
        String status = requestPath.substring(requestPath.lastIndexOf('/') + 1);
        if (status != 'Updated') {
            return 0;
        }

        List<Object> ids = (List<Object>)JSON.deserializeUntyped(
            RestContext.request.requestBody.toString());
        List<Account> accounts = new List<Account>();
        for (Object id : ids) {
            accounts.add(new Account(Id=(Id)(String)id, Description=status));
        }

        Integer updated = 0;
        for (Database.SaveResult result : Database.update(accounts, false)) {
            if (result.isSuccess()) {
                updated++;
            }
        }
        return updated;
    }
}
