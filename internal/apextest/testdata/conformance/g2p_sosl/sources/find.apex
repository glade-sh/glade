
Search.SearchResults found = Search.find($EXPRESSION);
List<String> values = new List<String>();
for (Search.SearchResult row : found.get('EntityDefinition')) {
    values.add(String.valueOf(row.getSObject().get('QualifiedApiName')) + '|' + String.valueOf(row.getSnippet()) + '|' + String.valueOf(row.getSnippet('Label')));
}
r = JSON.serialize(values);
