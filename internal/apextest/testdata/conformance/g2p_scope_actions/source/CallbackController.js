({load:function(cmp){var a=cmp.get("c.observe");a.setCallback(this,function(r){cmp.set("v.value",JSON.stringify([r.getState(),r.getReturnValue(),r.getError()]));});$A.enqueueAction(a);}})
