({
    load: function(cmp) {
        var req=cmp.get('c.auraAction');
        req.setCallback(this,function(response){
            cmp.set('v.result',response.getState()==='SUCCESS' ? response.getReturnValue() : '"transport-error"');
        });
        $A.enqueueAction(req);
    }
})
