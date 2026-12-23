trigger GridParcelFacets on GridParcel__c (before insert) { GridFacets.last=GridFacets.typed(); }
