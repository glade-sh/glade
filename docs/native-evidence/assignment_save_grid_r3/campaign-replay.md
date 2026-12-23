# Case assignment save campaign replay

Product revision `399b57715c75d1dae4124c60a2ce917d28a0a45f` was built with
Go 1.27.5 and CGO enabled. The replay selected 79 saved Case Apex probes
from the archived native join. Each probe had a complete observation at
every integer API from 50.0 through 68.0. The API 68.0 campaign base roster
contained all 79 probe IDs. The fold25 cluster roster was unavailable for
verifying individual U-cluster assignments or identifying the 30
lower-version pairs outside the plan count.

The archived Glade result differed from Salesforce in the `events` field
on every selected pair. At C line 98401, the API 68.0 user-mode Database
insert stored 401 Cases with zero assignments. Salesforce reported no update
events. The archived Glade result reported three before-update and
after-update pairs for batches of 200, 200, and 1.

The campaign revision already checks for an active rule before starting the
additional update when the save requests the default rule. The saved-Apex
fixtures omit the assignment-rule metadata. The replay matched each
probe's source and scratch-shape fingerprints to its native binding and
compared the complete named method, status, exception type, and message.
The replay used the fast grid runner with saved-method filters and two
method workers for the larger batches. The comparator came from revision
`15b4c2b3eca0581c5da29bd6079111c774783ff2`. The binary SHA-256 was
`36c01ee6ac77a330e49ec64820524c17a5f92e77752a3a3d2d3bdfacc0afa94d`.
The disposition table records the verdicts per probe and API range.

| API | Keys | Archived matches | Campaign matches |
| --- | ---: | ---: | ---: |
| 68.0 | 79 | 0 | 79 |
| 67.0 | 79 | 0 | 79 |
| 50.0–66.0 | 1,343 | 0 | 1,343 |
| Total | 1,501 | 0 | 1,501 |

The focused `apextest` runs passed at API 67.0 and 68.0. An initial combined
run hit the 10-minute Go test timeout. The focused rerun used `-timeout=0`.
The `vm` saved-project route test, `go vet` for `apextest` and `vm`, and
`internal/repoguard` passed. The replay found no need for a new native capture.

| Probe | Saved method | C line at 68.0 | APIs | Archived | Campaign |
| --- | --- | ---: | --- | --- | --- |
| `remaining-06c50700c1abc9d72ba01bda` | `Case_insert_userdatabase_chunk` | 98401 | 50.0–68.0 | Different | Equal |
| `remaining-079d8c4ed1c7572a6c8d3d34` | `Case_insert_save_followup` | 98591 | 50.0–68.0 | Different | Equal |
| `remaining-0931e6dac26b14726914c531` | `Case_update_scalar_after_atomic` | 98990 | 50.0–68.0 | Different | Equal |
| `remaining-0bdd288d3e9d91a75477a7db` | `Case_insert_options_outerbefore_partial` | 99579 | 50.0–68.0 | Different | Equal |
| `remaining-0e1c4914e4597320fbf44d88` | `Case_update_userstatement_chunk` | 100035 | 50.0–68.0 | Different | Equal |
| `remaining-0f2d71a3bbb5a10cef31af3f` | `Case_update_setoptions_before_partial` | 100358 | 50.0–68.0 | Different | Equal |
| `remaining-0fbe1bb89069499682c002fc` | `Case_update_statement_chunk` | 100548 | 50.0–68.0 | Different | Equal |
| `remaining-127b594e564bf0b61b9304d1` | `Case_insert_userstatement_before_atomic` | 101042 | 50.0–68.0 | Different | Equal |
| `remaining-16433214843146d72fce38f2` | `Case_insert_setoptions_chunk` | 101783 | 50.0–68.0 | Different | Equal |
| `remaining-1fb54389b359a674d3a3a64c` | `Case_update_save_followup` | 103892 | 50.0–68.0 | Different | Equal |
| `remaining-200beeda19461a23467e2709` | `Case_insert_options_retry_atomic` | 104025 | 50.0–68.0 | Different | Equal |
| `remaining-2259784c6895bbae953206dc` | `Case_insert_userdatabase_before_atomic` | 104747 | 50.0–68.0 | Different | Equal |
| `remaining-252a6f230688318f3334028b` | `Case_insert_scalar_before_atomic` | 105393 | 50.0–68.0 | Different | Equal |
| `remaining-2950b2459ff7a17dfce27734` | `Case_insert_options_before_atomic` | 106495 | 50.0–68.0 | Different | Equal |
| `remaining-2e6d07a9f0bf548b06413035` | `Case_update_options_chunkafter_partial` | 108110 | 50.0–68.0 | Different | Equal |
| `remaining-30e9ad6cfd226a39ae8058d9` | `Case_insert_scalar_after_partial` | 108604 | 50.0–68.0 | Different | Equal |
| `remaining-3f7065e8cbe0a5f4200734d0` | `Case_insert_options_chunkbefore_partial` | 112290 | 50.0–68.0 | Different | Equal |
| `remaining-3f8b13735eef00c81a40b293` | `Case_update_scalar_before_atomic` | 112328 | 50.0–68.0 | Different | Equal |
| `remaining-4376266bba9f2e6ba5a36336` | `Case_update_options_mixedbefore_partial` | 113373 | 50.0–68.0 | Different | Equal |
| `remaining-43cd28dc27e0b97ebd8a752a` | `Case_update_userdatabase_before_partial` | 113506 | 50.0–68.0 | Different | Equal |
| `remaining-45a69dd7ccf5c728ab62186a` | `Case_update_scalar_after_partial` | 114019 | 50.0–68.0 | Different | Equal |
| `remaining-499f035c80f46c6b39158fd0` | `Case_insert_userstatement_after_atomic` | 114950 | 50.0–68.0 | Different | Equal |
| `remaining-4a51e3d26166985afcdeef27` | `Case_update_options_retry_atomic` | 115159 | 50.0–68.0 | Different | Equal |
| `remaining-4ce28ffbefa6cc29f8133d64` | `Case_update_userdatabase_chunk` | 115805 | 50.0–68.0 | Different | Equal |
| `remaining-4d3412808ef7745127612cd1` | `Case_update_options_alreadyowned_partial` | 115938 | 50.0–68.0 | Different | Equal |
| `remaining-4f9fdf4cc0e97491e478bc9c` | `Case_update_userdatabase_after_atomic` | 116508 | 50.0–68.0 | Different | Equal |
| `remaining-50919c8eb9608e582a7f35aa` | `Case_update_options_after_atomic` | 116679 | 50.0–68.0 | Different | Equal |
| `remaining-6074aa741d877b1a2c2712cd` | `Case_update_setoptions_headerpartial_partial` | 120346 | 50.0–68.0 | Different | Equal |
| `remaining-6264eac54456a7f4034ed92b` | `Case_insert_statement_chunk` | 120688 | 50.0–68.0 | Different | Equal |
| `remaining-691435faffa2f540da76ba43` | `Case_insert_options_mixedbefore_atomic` | 122607 | 50.0–68.0 | Different | Equal |
| `remaining-6ba6d3249e2fa6ff3d64eed6` | `Case_update_statement_after_atomic` | 123196 | 50.0–68.0 | Different | Equal |
| `remaining-6e546438956acc6b63645636` | `Case_insert_options_after_partial` | 123766 | 50.0–68.0 | Different | Equal |
| `remaining-779839009b95c3ed302bd554` | `Case_insert_options_unmatched_partial` | 125989 | 50.0–68.0 | Different | Equal |
| `remaining-788f39701fc5132c2125360c` | `Case_update_options_mixedbefore_atomic` | 126179 | 50.0–68.0 | Different | Equal |
| `remaining-811e98d5b2d165cf841e030d` | `Case_insert_scalar_before_partial` | 128155 | 50.0–68.0 | Different | Equal |
| `remaining-81cab3241a6c20ae70f66f83` | `Case_insert_options_outerpostbefore_partial` | 128307 | 50.0–68.0 | Different | Equal |
| `remaining-86441404eba9d3cd006e54a6` | `Case_update_options_chunkbefore_partial` | 129447 | 50.0–68.0 | Different | Equal |
| `remaining-87d1af86055228ceddb22839` | `Case_update_userstatement_before_atomic` | 129732 | 50.0–68.0 | Different | Equal |
| `remaining-88eea6292f69074d9ca2abcf` | `Case_insert_userdatabase_after_partial` | 130036 | 50.0–68.0 | Different | Equal |
| `remaining-8a5ace3a7e7216dff8ee1779` | `Case_insert_options_retry_partial` | 130473 | 50.0–68.0 | Different | Equal |
| `remaining-8cf137fd6623823b1fee8ef3` | `Case_update_userdatabase_before_atomic` | 130986 | 50.0–68.0 | Different | Equal |
| `remaining-8cf2924502bd561f56ac3248` | `Case_insert_options_after_atomic` | 131005 | 50.0–68.0 | Different | Equal |
| `remaining-8dbc38fa74c74fbf1966af3f` | `Case_update_userdatabase_after_partial` | 131214 | 50.0–68.0 | Different | Equal |
| `remaining-8efd145410f1438a2b4ab786` | `Case_insert_setoptions_after_atomic` | 131461 | 50.0–68.0 | Different | Equal |
| `remaining-94ea638a70c57b78e9a682c7` | `Case_insert_userdatabase_after_atomic` | 132886 | 50.0–68.0 | Different | Equal |
| `remaining-955744b3f53b3deb243d714f` | `Case_update_options_before_partial` | 133019 | 50.0–68.0 | Different | Equal |
| `remaining-9f2ef449c935459252994444` | `Case_update_userstatement_after_atomic` | 135641 | 50.0–68.0 | Different | Equal |
| `remaining-a4e1344a8fbda40f492b3a84` | `Case_insert_options_chunk` | 136933 | 50.0–68.0 | Different | Equal |
| `remaining-a5d71102342f506f4ad0d9be` | `Case_insert_options_outerafter_partial` | 137199 | 50.0–68.0 | Different | Equal |
| `remaining-b4b58fd4d3772eee0287394f` | `Case_update_options_outerpostbefore_partial` | 140581 | 50.0–68.0 | Different | Equal |
| `remaining-b6f92d9f4aea123f0a202763` | `Case_update_options_outerpostafter_partial` | 141246 | 50.0–68.0 | Different | Equal |
| `remaining-b7fd080505277d23723b64e6` | `Case_update_options_outerbefore_partial` | 141550 | 50.0–68.0 | Different | Equal |
| `remaining-bf6fc96433f64ca78315393a` | `Case_insert_options_outerpostafter_partial` | 143317 | 50.0–68.0 | Different | Equal |
| `remaining-c083e20f42160690ee454e16` | `Case_insert_userstatement_chunk` | 143507 | 50.0–68.0 | Different | Equal |
| `remaining-c20de02d138c8a757f567e87` | `Case_update_setoptions_after_atomic` | 143811 | 50.0–68.0 | Different | Equal |
| `remaining-c3db6ffcd2586e7b19d72451` | `Case_update_scalar_before_atomic` | 144191 | 50.0–68.0 | Different | Equal |
| `remaining-c89bfa6ab70216492feb6382` | `Case_insert_setoptions_after_partial` | 145179 | 50.0–68.0 | Different | Equal |
| `remaining-ca94c72e66cac6034255396d` | `Case_update_options_chunk` | 145711 | 50.0–68.0 | Different | Equal |
| `remaining-cc20932ace26e9e8ec7548b6` | `Case_insert_options_mixedbefore_partial` | 146015 | 50.0–68.0 | Different | Equal |
| `remaining-d406c422923434f07319e9cf` | `Case_insert_scalar_after_atomic` | 147763 | 50.0–68.0 | Different | Equal |
| `remaining-d7ac9481e62ac6dd0543ad87` | `Case_insert_options_chunkafter_partial` | 148732 | 50.0–68.0 | Different | Equal |
| `remaining-d903563a093c970868ba6f76` | `Case_update_statement_before_atomic` | 148979 | 50.0–68.0 | Different | Equal |
| `remaining-dc58db343d791f979c05acc9` | `Case_update_options_before_atomic` | 149739 | 50.0–68.0 | Different | Equal |
| `remaining-de4b517676a168d04cbe2a03` | `Case_update_setoptions_chunk` | 150347 | 50.0–68.0 | Different | Equal |
| `remaining-debe4d564fa61222135cc4d9` | `Case_update_scalar_before_partial` | 150404 | 50.0–68.0 | Different | Equal |
| `remaining-e435ae096489b4c5b3d1fd8a` | `Case_insert_userdatabase_before_partial` | 151544 | 50.0–68.0 | Different | Equal |
| `remaining-e4ba2273316f282d9fcd33df` | `Case_insert_statement_after_atomic` | 151715 | 50.0–68.0 | Different | Equal |
| `remaining-e58e87032fdf9014e4dfbeb2` | `Case_update_options_retry_partial` | 151981 | 50.0–68.0 | Different | Equal |
| `remaining-e80d32c792b4c6534d049c4e` | `Case_insert_statement_before_atomic` | 152570 | 50.0–68.0 | Different | Equal |
| `remaining-e8d7321ea28069fd6a8a6f4e` | `Case_update_options_after_partial` | 152836 | 50.0–68.0 | Different | Equal |
| `remaining-ead8a5fc505fc7ef941b120e` | `Case_insert_setoptions_before_atomic` | 153387 | 50.0–68.0 | Different | Equal |
| `remaining-eb31fc15da771cd77bb27dfa` | `Case_insert_options_before_partial` | 153482 | 50.0–68.0 | Different | Equal |
| `remaining-ebdd78df0512715c8f1be854` | `Case_insert_setoptions_headerpartial_partial` | 153691 | 50.0–68.0 | Different | Equal |
| `remaining-f5c97e48bd4abc8b5a3ea65a` | `Case_update_options_outerafter_partial` | 155838 | 50.0–68.0 | Different | Equal |
| `remaining-fda12e943d7a26f8773e8808` | `Case_update_setoptions_before_atomic` | 157510 | 50.0–68.0 | Different | Equal |
| `remaining-fe21702c0adce404436a63ff` | `Case_insert_setoptions_before_partial` | 157624 | 50.0–68.0 | Different | Equal |
| `remaining-fe3076732b10f8aba614bc1a` | `Case_update_options_unmatched_partial` | 157643 | 50.0–68.0 | Different | Equal |
| `remaining-fe3db0d3c2e9fd9770fa786a` | `Case_update_setoptions_after_partial` | 157700 | 50.0–68.0 | Different | Equal |
| `remaining-ff092ec5a6a34283754df4f0` | `Case_insert_scalar_before_atomic` | 157928 | 50.0–68.0 | Different | Equal |
