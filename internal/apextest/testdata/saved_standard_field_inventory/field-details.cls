@IsTest private class FIELDCLASS {
        private static void measure(String objectName, List<String> fields) {
            Schema.SObjectType obj=Schema.getGlobalDescribe().get(objectName);
            if(obj==null) return;
            Map<String,Schema.SObjectField> tokens=obj.getDescribe().fields.getMap();
            for(String key : fields) {
                Schema.SObjectField token=tokens.get(key);
                if(token==null) continue;
                Schema.DescribeFieldResult field=token.getDescribe();
                List<String> refs=new List<String>();
                for(Schema.SObjectType ref : field.getReferenceTo()) refs.add(ref.getDescribe().getName());
                System.debug('FACET:'+JSON.serialize(new List<Object>{
                    objectName,field.getName(),field.getType().name(),field.getLength(),field.getPrecision(),field.getScale(),
                    field.isNillable(),field.isCreateable(),field.isUpdateable(),field.isDefaultedOnCreate(),field.getRelationshipName(),refs
                }));
            }
        }
        @IsTest static void group0(){measure('ApptBundleAggrPolicy',new List<String>{'aggregationorder','bundlememberaddifieldname','bundlememberfieldname','constantvalue','datevalue','doesallowduplicatestrings','downscalesortdirection','maxbundleduration','shouldupdateoncreationonly'});
measure('Asset',new List<String>{'availability','averageuptimeperday','consequenceoffailure','currentamount','currentlifecycleenddate','currentquantity','digitalassetstatus','haslifecyclemanagement','lifecycleenddate','lifecyclestartdate','manufacturedate','meantimebetweenfailures','meantimetorepair','productdescription','productfamily','reliability','sumdowntime','sumunplanneddowntime','totallifecycleamount','uptimerecordend','uptimerecordstart'});
measure('AssignedResource',new List<String>{'actualtraveltime','estimatedtraveltime','istravelfromhomebase','transaction','traveltimebuffer'});
measure('AuthorizationFormText',new List<String>{'detailauthorizationformtext'});
measure('CollaborationGroup',new List<String>{'groupemail'});
measure('CommSubscriptionConsent',new List<String>{'effectivetodate'});
measure('ContactPointConsent',new List<String>{'engagementchanneltypeid'});
measure('ContactPointTypeConsent',new List<String>{'engagementchanneltypeid'});}
@IsTest static void group1(){measure('Contract',new List<String>{'name','pricebook2id'});
measure('DevopsRequestInfo',new List<String>{'parentrequestinfoid'});
measure('EmailMessage',new List<String>{'source'});
measure('Event',new List<String>{'activityrecurrence2exceptionid','activityrecurrence2id'});
measure('ExtlRecShrStagedRecord',new List<String>{'isdeleted','name','payload','sourcename'});
measure('FinanceTransaction',new List<String>{'adjustmentamount','basecurrencyamount','basecurrencybalance','basecurrencyfxdate','basecurrencyfxrate','basecurrencyisocode','chargeamount','duedate','eventaction','eventtype','financesystemintegrationmode','financesystemintegrationstatus','financesystemname','financesystemtransactionnumber','financetransactionnumber','impactamount','isdeleted','lastreferenceddate','lastvieweddate','originalcreditglaccountname','originalcreditglaccountnumber','originaldebitglaccountname','originaldebitglaccountnumber','originaleventaction','originaleventtype','originalfinancebookname','originalfinanceperiodenddate','originalfinanceperiodname','originalfinanceperiodstartdate','originalfinanceperiodstatus','originalglrulename','originalgltreatmentname','originalreferenceentitytype','ownerid','resultingbalance','subtotal','taxamount'});
measure('ListEmail',new List<String>{'pardotasset','pardotexternalid','pardottenant'});
measure('Location',new List<String>{'closedate','constructionenddate','constructionstartdate','drivingdirections','latitude','location','locationlevel','longitude','opendate','possessiondate','remodelenddate','remodelstartdate','timezone'});}
@IsTest static void group2(){measure('MessagingChannel',new List<String>{'criticalwaittime','islinkedrecordopenedassubtab','isusermatchbyexternalidonly','linkingpreference','targetuserid'});
measure('MessagingEndUser',new List<String>{'hasinitialresponsesent','language','leadid','messagingexternaluserkey'});
measure('MessagingSession',new List<String>{'enduserlanguage','leadid','suspendedbytype'});
measure('OpportunityLineItem',new List<String>{'subtotal'});
measure('PartyConsent',new List<String>{'doubleconsentcapturedate','effectivefrom','effectiveto'});
measure('Product2',new List<String>{'sellerid','sourceproductid'});
measure('ProductRequest',new List<String>{'processtype'});
measure('ReturnOrder',new List<String>{'processtype'});}
@IsTest static void group3(){measure('ServiceAppointment',new List<String>{'isbundle','isbundlemember','ismanuallybundled','traveltimebuffer'});
measure('ServiceResource',new List<String>{'iscapacitybased','isoptimizationcapable','lastknownlatitude','lastknownlocation','lastknownlocationdate','lastknownlongitude','paygroupid'});
measure('ServiceTerritory',new List<String>{'avgtraveltime','traveltimebuffer'});
measure('Shift',new List<String>{'isholidayshift','isnonstandard'});
measure('Shipment',new List<String>{'actualdeliverydate','description','expecteddeliverydate','provider','shipfromaddress','shipfromcity','shipfromcountry','shipfromgeocodeaccuracy','shipfromlatitude','shipfromlongitude','shipfrompostalcode','shipfromstate','shipfromstreet','shiptoaddress','shiptocity','shiptocountry','shiptogeocodeaccuracy','shiptolatitude','shiptolongitude','shiptopostalcode','shiptostate','shiptostreet','status','trackingnumber','trackingurl'});
measure('ShipmentItem',new List<String>{'returnorderlineitemid'});
measure('Swarm',new List<String>{'appname','expertnotificationkey','expertroomid'});
measure('User',new List<String>{'jigsawimportlimitoverride','userpermissionsjigsawprospectinguser','userpermissionssiteforcecontributoruser','userpermissionssiteforcepublisheruser','userpermissionsworkdotcomuserfeature','userpreferenceshidelegacyretirementmodal','userpreferencesjigsawlistuser','userpreferencessendlistemailthroughexternalservice'});}
@IsTest static void group4(){measure('WorkCapacityLimit',new List<String>{'serviceterritoryid'});
measure('WorkCapacityUsage',new List<String>{'serviceterritoryid'});
measure('WorkDemographic',new List<String>{'historicalworkloadid','isdeleted','sourceentity'});
measure('WorkOrder',new List<String>{'isgeneratedfrommaintenanceplan','minimumcrewsize','postworksummary','preworkbriefprompttemplate','recommendedcrewsize','servicereportlanguage'});
measure('WorkOrderLineItem',new List<String>{'isgeneratedfrommaintenanceplan','minimumcrewsize','recommendedcrewsize'});
measure('WorkType',new List<String>{'minimumcrewsize','recommendedcrewsize'});
measure('WorkforceCapacity',new List<String>{'isdeleted'});
measure('WorkforceCapacityUnit',new List<String>{'adjustedcount','assignedmaxcount','assignedtotalcountrounded','availablemaxcount','availabletotalcountrounded','isdeleted','shiftduration','shifttemplatestarttime','upperlevelunitid','zoneddatetime'});}
    }