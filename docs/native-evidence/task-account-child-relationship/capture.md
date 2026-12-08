# Task Account child relationship name

Two saved tests inspect Account child relationships for Task. At APIs 50, 58, 62 and 68, native reports the `Task.AccountId` relationship name as null and the distinct `Task.WhatId` relationship name as `Tasks`. Glade reports `Tasks` for both at 50 and 58, then matches native at 62 and 68. The rows include four differences and four matching controls. One test reports its capture through an assertion and one through a custom exception. Native scratch deletion was verified and Glade used the bound Tier 1 binary.

No native boundary B is established: no native change is observed at the four samples, and intermediate versions and anonymous execution have not been measured. The pinned `internal/vm/task_account_child_relationship.go` `capturedTaskAccountChildRelationship` preserves the null name for this exact shape only at APIs 62–68; `internal/vm/describe_runtime.go` uses that predicate. Other child relationships are unmeasured here.
