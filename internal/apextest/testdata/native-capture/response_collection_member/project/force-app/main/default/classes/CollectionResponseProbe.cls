@IsTest
private class CollectionResponseProbe {
    private static List<String> shapes() {
        return new List<String>{'raw-null', 'missing', 'explicit-null', 'empty', 'populated'};
    }

    private class ResponseStub implements WebServiceMock {
        public List<String> seen = new List<String>();

        public void doInvoke(Object stub, Object request, Map<String, Object> response,
            String endpoint, String soapAction, String requestName, String responseNS,
            String responseName, String responseType) {
            String shape = ((CollectionPort.Request)request).shape;
            seen.add(shape);
            ProbeResponse value;
            if (shape != 'raw-null') {
                value = new ProbeResponse();
                if (shape == 'explicit-null') {
                    value.items = null;
                } else if (shape == 'empty') {
                    value.items = new List<String>();
                } else if (shape == 'populated') {
                    value.items = new List<String>{'one', 'two'};
                }
            }
            response.put('response_x', value);
        }
    }

    private static String observe(ProbeResponse result) {
        if (result == null) return 'no wrapper';
        String state = result.items == null ? 'null member' : 'list';
        return state + '=' + JSON.serialize(result.items);
    }

    @IsTest static void direct() {
        List<String> rows = new List<String>();
        List<String> bodies = new List<String>{'null', '{}', '{"items":null}', '{"items":[]}', '{"items":["one","two"]}'};
        List<String> labels = shapes();
        for (Integer i = 0; i < bodies.size(); i++) {
            String outcome;
            try {
                ProbeResponse result = (ProbeResponse)JSON.deserialize(bodies[i], ProbeResponse.class);
                outcome = observe(result);
            } catch (Exception e) {
                outcome = 'exception=' + e.getTypeName() + ' ' + e.getMessage();
            }
            rows.add(labels[i] + '~' + outcome);
        }
        System.assertEquals('raw-null~no wrapper|missing~null member=null|explicit-null~null member=null|empty~list=[]|populated~list=["one","two"]', String.join(rows, '|'));
    }

    @IsTest static void boundary() {
        ResponseStub stub = new ResponseStub();
        Test.setMock(WebServiceMock.class, stub);
        List<String> rows = new List<String>();
        for (String shape : shapes()) {
            String outcome;
            try {
                outcome = observe(new CollectionPort().fetch(shape));
            } catch (Exception e) {
                outcome = 'exception=' + e.getTypeName() + ' ' + e.getMessage();
            }
            rows.add(shape + '~' + outcome);
        }
        System.assertEquals(shapes(), stub.seen);
        System.assertEquals('raw-null~no wrapper|missing~null member=null|explicit-null~null member=null|empty~list=[]|populated~list=["one","two"]', String.join(rows, '|'));
    }
}
