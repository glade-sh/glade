# Inherited final field assignment in a constructor

The saved test calls a child constructor which assigns an already initialized, private inherited final field. Both class sources are required. At APIs 50, 58, 59, 60, 61, 62 and 68, native reaches the test and reports `System.FinalException: Final variable has already been initialized`. At 50 and 58–61, Glade instead rejects the dependency class during compilation; it matches the native test result at 62 and 68. The native result has no observed change in these seven sampled versions. Glade changes between 61 and 62 for this shape; the anonymous route has not been measured. Native scratch deletion was verified, and Glade used the bound binary.

Inspect `internal/sema/inherited_final_diagnostics.go` and `internal/sema/sema_checks.go` for the compilation check. The captured rows do not justify a rule for other inherited fields or constructor shapes.
