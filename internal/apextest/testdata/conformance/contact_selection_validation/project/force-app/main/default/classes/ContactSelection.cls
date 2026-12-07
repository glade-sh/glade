public class ContactSelection {
    public class Result {
        public Id contactId;
        public Boolean eligible;

        public Result(Id contactId, Boolean eligible) {
            this.contactId = contactId;
            this.eligible = eligible;
        }
    }

    public interface Selector {
        Result forContact(Id contactId);
    }

    public class FixtureSelector implements Selector {
        private Boolean eligible;

        public FixtureSelector(Boolean eligible) {
            this.eligible = eligible;
        }

        public Result forContact(Id contactId) {
            Contact matched = [SELECT Id FROM Contact WHERE Id = :contactId];
            return new Result(matched.Id, eligible);
        }
    }

    public static Boolean usePaddedLabel = false;
    public static Selector source;
    public static Map<String, Object> beforeGuard;

    public static Map<String, Object> observe(Id contactId, Boolean eligible) {
        ContactSelection.source = new FixtureSelector(eligible);
        ContactSelection.beforeGuard = null;
        Case candidate = new Case(ContactId = contactId, Subject = 'Selection fixture',
                                  Origin = 'Phone', Status = 'New');
        Database.SaveResult row = Database.insert(candidate, false);
        List<Object> errors = new List<Object>();
        for (Database.Error error : row.getErrors()) {
            errors.add(new Map<String, Object>{
                'status' => String.valueOf(error.getStatusCode()),
                'message' => error.getMessage(),
                'fields' => error.getFields()
            });
        }
        return new Map<String, Object>{
            'beforeGuard' => ContactSelection.beforeGuard,
            'success' => row.isSuccess(),
            'errors' => errors
        };
    }
}
