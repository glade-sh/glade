List<String> a = new List<String>{'b', 'a'};
a.sort(Collator.getInstance());
observed = 'COLLATOR_OBS|' + String.join(a, ',');
