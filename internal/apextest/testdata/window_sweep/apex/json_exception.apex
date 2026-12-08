try {
  String encoded = JSON.serialize(new SwpException('fixture-only'));
  observed = String.isBlank(encoded) ? 'EMPTY' : 'SERIALIZED';
} catch (System.JSONException e) {
  observed = 'JSON_EXCEPTION:' + e.getMessage();
}
