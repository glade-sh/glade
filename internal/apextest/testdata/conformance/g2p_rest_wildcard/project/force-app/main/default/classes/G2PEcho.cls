@RestResource(urlMapping='/SyntheticEcho/*')
global class G2PEcho {
    global static void echo() {
        RestRequest req = RestContext.request;
        Map<String,Object> fields = new Map<String,Object>();
        fields.put('requestURI',req.requestURI);
        fields.put('resourcePath',req.resourcePath);
        fields.put('params',req.params);
        RestContext.response.responseBody = Blob.valueOf(JSON.serialize(fields));
    }
    @HttpPatch global static void doPatch() { echo(); }
    @HttpGet global static void doGet() { echo(); }
    @HttpPut global static void doPut() { echo(); }
    @HttpPost global static void doPost() { echo(); }
    @HttpDelete global static void doDelete() { echo(); }
}
