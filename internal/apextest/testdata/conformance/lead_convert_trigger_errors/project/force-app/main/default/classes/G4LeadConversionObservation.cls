public class G4LeadConversionObservation {
    public static Map<String, Object> observe() {
        Map<String, Object> observations = new Map<String, Object>();
        for (String variant : new List<String>{'Lead', 'Reverse', 'Same', 'Record', 'Repeat', 'Mix'}) {
            for (Boolean allOrNone : new List<Boolean>{false, true}) {
                Lead row = new Lead(LastName = variant + ' Probe', Company = 'Probe Company');
                insert row;
                Database.LeadConvert conversion = new Database.LeadConvert();
                conversion.setLeadId(row.Id);
                conversion.setConvertedStatus([SELECT MasterLabel FROM LeadStatus WHERE IsConverted = true LIMIT 1].MasterLabel);
                conversion.setDoNotCreateOpportunity(true);
                List<Object> details = new List<Object>();
                try {
                    Database.LeadConvertResult result = Database.convertLead(conversion, allOrNone);
                    System.assertEquals(false, allOrNone);
                    System.assertEquals(false, result.isSuccess());
                    for (Database.Error error : result.getErrors()) {
                        details.add(new List<Object>{String.valueOf(error.getStatusCode()), error.getMessage(), error.getFields()});
                    }
                } catch (DmlException error) {
                    System.assertEquals(true, allOrNone);
                    for (Integer i = 0; i < error.getNumDml(); i++) {
                        details.add(new List<Object>{String.valueOf(error.getDmlStatusCode(i)), error.getDmlMessage(i), error.getDmlFieldNames(i)});
                    }
                }
                observations.put(variant + ' allOrNone=' + allOrNone, details);
            }
        }
        return observations;
    }
}
