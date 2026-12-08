({
    load: function(component) {
        var action = component.get("c.counts");
        action.setCallback(this, function(response) {
            component.set("v.outcome", response.getState() === "SUCCESS"
                ? JSON.stringify(response.getReturnValue()) : response.getState());
        });
        $A.enqueueAction(action);
    }
})