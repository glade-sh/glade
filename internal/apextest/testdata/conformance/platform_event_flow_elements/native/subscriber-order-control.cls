@IsTest private class SubscriberOrderControl {
          @IsTest static void probeDelivery() {
            Test.getEventBus().deliver();
            System.assert(ElementProbe.send('IndependentSubscriberOrder','order'));
            Test.getEventBus().deliver();
            List<String> phases=new List<String>();
            for(ElementLog__c item:[SELECT Phase__c FROM ElementLog__c WHERE Name='IndependentSubscriberOrder' ORDER BY CreatedDate,Id]) phases.add(item.Phase__c);
            System.assert(false,'SUBSCRIBER_ORDER|order|'+String.join(phases,','));
          }
        }