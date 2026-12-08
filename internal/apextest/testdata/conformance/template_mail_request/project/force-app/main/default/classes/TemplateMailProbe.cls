@IsTest(SeeAllData=false)
private class TemplateMailProbe {
    private static Id deployedTemplate() {
        return [SELECT Id FROM EmailTemplate WHERE DeveloperName = 'OwnedProbeLetter' LIMIT 1].Id;
    }

    private static void observe(String templateValue, String body, Boolean guarded, Boolean send, Id target) {
        TemplateMailRequest request = new TemplateMailRequest();
        String outcome;
        try {
            request.stage = 'setToAddresses';
            request.message.setToAddresses(new String[]{'recipient@example.invalid'});
            if (guarded) {
                request.configure(templateValue, body);
            } else {
                request.apply(templateValue, body);
            }
            request.stage = 'getTemplateId';
            Id actual = request.message.getTemplateId();
            Boolean matches = templateValue == null ? actual == null : String.valueOf(actual) == templateValue;
            outcome = 'templateMatches=' + matches;
            if (send) {
                request.stage = 'setSubject';
                request.message.setSubject('Example');
                if (target != null) {
                    request.stage = 'setTargetObjectId';
                    request.message.setTargetObjectId(target);
                    request.stage = 'setTreatTargetObjectAsRecipient';
                    request.message.setTreatTargetObjectAsRecipient(false);
                }
                request.stage = 'setSaveAsActivity';
                request.message.setSaveAsActivity(false);
                request.stage = 'sendEmail';
                Messaging.SendEmailResult result = Messaging.sendEmail(new Messaging.Email[]{request.message}, false)[0];
                outcome += result.isSuccess() ? '|sent' : '|' + result.getErrors()[0].getStatusCode();
            }
        } catch (Exception ex) {
            outcome = request.stage + '|' + ex.getTypeName() + '|' + ex.getMessage();
        }
        System.assert(false, 'OBS|guard=' + request.conflicts + '|' + outcome);
    }

    @IsTest static void bothGuard() {
        observe('bad', 'Example body', true, false, null);
    }

    @IsTest static void bodyOnly() {
        observe(null, 'Example body', true, true, null);
    }

    @IsTest static void badOnly() {
        observe('bad', null, true, true, null);
    }

    @IsTest static void ownedOnly() {
        Contact recipient = new Contact(LastName='Example', Email='recipient@example.invalid');
        insert recipient;
        observe(String.valueOf(deployedTemplate()), null, true, true, recipient.Id);
    }

    @IsTest static void ownedBoth() {
        observe(String.valueOf(deployedTemplate()), 'Example body', true, false, null);
    }

    @IsTest static void directBoth() {
        observe('bad', 'Example body', false, false, null);
    }

    @IsTest static void directOwned() {
        observe(String.valueOf(deployedTemplate()), 'Example body', false, false, null);
    }

    @IsTest static void conversionControls() {
        Id owned = deployedTemplate();
        String shortId = String.valueOf(owned).substring(0, 15);
        Messaging.SingleEmailMessage message = new Messaging.SingleEmailMessage();
        message.setTemplateId(shortId);
        List<String> observations = new List<String>{'shortMatches=' + (message.getTemplateId() == owned)};
        // Each rejected assignment must preserve the template already set.
        for (String value : new List<String>{'', 'bad', shortId + 'X', shortId.substring(0, 14) + '!'}) {
            try {
                message.setTemplateId(value);
                observations.add('accepted');
            } catch (Exception ex) {
                observations.add(ex.getTypeName() + ',' + (ex.getMessage() == 'Invalid id: ' + value)
                    + ',' + (message.getTemplateId() == owned));
            }
        }
        message.setTemplateId(null);
        observations.add('cleared=' + (message.getTemplateId() == null));
        System.assert(false, 'OBS|' + String.join(observations, '|'));
    }
}
