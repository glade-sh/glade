public class CollectionPort {
    public class Request {
        public String shape;
        private String[] shape_type_info = new String[]{'shape', 'urn:probe', 'string', '1', '1', 'false'};
        private String[] apex_schema_type_info = new String[]{'urn:probe', 'true', 'false'};
        private String[] field_order_type_info = new String[]{'shape'};
    }

    public ProbeResponse fetch(String shape) {
        Request request = new Request();
        request.shape = shape;
        Map<String, ProbeResponse> response = new Map<String, ProbeResponse>{'response_x' => null};
        WebServiceCallout.invoke(this, request, response, new String[]{
            'https://probe.invalid/soap', 'urn:probe', 'urn:probe', 'fetch',
            'urn:probe', 'fetchResponse', 'ProbeResponse'
        });
        return response.get('response_x');
    }
}
