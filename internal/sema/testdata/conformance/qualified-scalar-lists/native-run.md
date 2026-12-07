# Qualified scalar list capture

Anonymous Apex and saved test classes at APIs 50.0 through 68.0 reject
the System-qualified scalar list types before executing the widened cast.
The unqualified controls compile and reach the cast.

Source: advisor commit 470754e2193c3a6d96cd64b3d24f52e1e54bf8c7, R3G4-28.
