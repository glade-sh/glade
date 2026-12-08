@IsTest
private with sharing class G2pFlowSharingReview {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    @IsTest static void routes() {
        G2pFix.Seed rows = new G2pFix.Seed();
        User reader = G2pFix.user('G2p Reader');
        Map<String, String> observed = new Map<String, String>();
        System.runAs(reader) {
            for (String name : new List<String>{
                'G2pGetWithSharing', 'G2pGetDefault', 'G2pGetWithoutSharing',
                'G2pWithWith', 'G2pWithDefault', 'G2pWithWithout', 'G2pWithoutWith', 'G2pWithoutDefault'
            }) {
                Map<String, Object> params = new Map<String, Object>{'contactId' => (String) rows.child};
                try {
                    Flow.Interview interview = Flow.Interview.createInterview(name, params);
                    interview.start();
                    Object value = interview.getVariableValue('foundId');
                    observed.put(name + '.Interview', label(value, rows.child));
                } catch (Exception e) {
                    observed.put(name + '.Interview', 'exception:' + e.getTypeName());
                }
                try {
                    Invocable.Action action = Invocable.Action.createCustomAction('flow', name);
                    action.setInvocations(new List<Map<String, Object>>{params});
                    Invocable.Action.Result result = action.invoke()[0];
                    observed.put(name + '.Action', result.isSuccess() ? label(result.getOutputParameters().get('foundId'), rows.child) : 'failed');
                } catch (Exception e) {
                    observed.put(name + '.Action', 'exception:' + e.getTypeName());
                }
            }
        }
        System.assert(false, 'G2P_FLOW_ROUTES|' + JSON.serialize(observed));
    }

    static String label(Object value, Id child) {
        return value == null ? 'null' : (value == (String) child ? 'child' : 'other');
    }
}
