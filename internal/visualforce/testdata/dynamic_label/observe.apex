for (String key : new List<String>{'GardenNotice','MissingNotice','gardennotice',''}) {
    PageReference ref = new PageReference('/apex/GardenDisplay__MAJOR__');
    ref.getParameters().put('key', key);
    try {
        String body = ref.getContent().toString();
        System.debug('LABEL|' + key + '|' + body.substringBetween('BEGIN','END'));
    } catch (Exception e) {
        System.debug('ERROR|' + key + '|' + e.getTypeName() + '|' + e.getMessage());
    }
}
