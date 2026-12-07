FlowDefinitionView found = [
    SELECT ApiName, Label, Description FROM FlowDefinitionView
    WHERE ApiName = 'ExampleNoDescription'
];
FlowDefinitionView control = [
    SELECT ApiName, Label, Description FROM FlowDefinitionView
    WHERE ApiName = 'ExampleWithDescription'
];
System.assertEquals('Example No Description', found.Label);
System.assertEquals('Example With Description', control.Label);
System.debug(found.ApiName + '=' + JSON.serialize(found.Description));
System.debug(control.ApiName + '=' + JSON.serialize(control.Description));
